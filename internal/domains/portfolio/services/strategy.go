package services

import (
	"math"
	"time"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/portfolio/stores"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type StrategyService interface {
	GetByPortfolioID(ctx *gofr.Context, portfolioID, userID int) (*Strategy, error)
	GetByID(ctx *gofr.Context, id, userID int) (*Strategy, error)
	Create(ctx *gofr.Context, payload *StrategyCreate) (*Strategy, error)
	Patch(ctx *gofr.Context, id int, payload *StrategyUpdate) (*Strategy, error)
}

type Strategy struct {
	ID                int
	PortfolioID       int
	Name              string
	RebalanceInterval int
	NoOfHoldings      int
	CreatedAt         time.Time
	UpdatedAt         time.Time
	StrategyMetrics   []*StrategyMetric
}

type StrategyMetric struct {
	ID         int
	StrategyID int
	MetricID   int
	Name       string
	Type       string
	Period     int
	Indicator  string
	Weight     float64
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Metric     *client.Metric
}

type StrategyCreate struct {
	UserID            int
	PortfolioID       int
	RebalanceInterval int
	NoOfHoldings      int
	Name              string
	StrategyMetrics   []*struct {
		MetricID int
		Weight   float64
	}
}

type StrategyUpdate struct {
	UserID            int
	Name              string
	RebalanceInterval int
	NoOfHoldings      int
	StrategyMetrics   []*struct {
		MetricID int
		Weight   float64
	}
}

type strategyService struct {
	securityServiceClient client.SecurityClient
	portfolioStore        stores.PortfolioStore
	store                 stores.StrategyStore
}

func NewStrategyService(securityServiceClient client.SecurityClient,
	portfolioStore stores.PortfolioStore, store stores.StrategyStore) *strategyService {
	return &strategyService{
		securityServiceClient: securityServiceClient,
		portfolioStore:        portfolioStore,
		store:                 store,
	}
}

func (s *strategyService) GetByPortfolioID(ctx *gofr.Context, portfolioID, userID int) (*Strategy, error) {
	portfolio, err := s.portfolioStore.Retrieve(ctx, portfolioID)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != userID {
		return nil, ErrForbidden
	}

	filter := &stores.StrategyFilter{
		PortfolioIDs: []int{portfolioID},
	}

	strategies, err := s.store.Index(ctx, filter, 1, 0)
	if err != nil {
		return nil, err
	}

	if len(strategies) == 0 {
		return nil, ErrPortfolioStrategyNotFound
	}

	return s.buildResp(ctx, strategies[0])
}

func (s *strategyService) GetByID(ctx *gofr.Context, id, userID int) (*Strategy, error) {
	strategy, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return nil, err
	}

	portfolio, err := s.portfolioStore.Retrieve(ctx, strategy.PortfolioID)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != userID {
		return nil, ErrForbidden
	}

	return s.buildResp(ctx, strategy)
}

func (s *strategyService) Create(ctx *gofr.Context, payload *StrategyCreate) (*Strategy, error) {
	portfolio, err := s.portfolioStore.Retrieve(ctx, payload.PortfolioID)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != payload.UserID {
		return nil, ErrForbidden
	}

	model := &stores.Strategy{
		PortfolioID:       payload.PortfolioID,
		Name:              payload.Name,
		RebalanceInterval: payload.RebalanceInterval,
		NoOfHoldings:      payload.NoOfHoldings,
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
		StrategyMetrics:   make([]*stores.StrategyMetric, len(payload.StrategyMetrics)),
	}

	var sumWeights float64

	for i := range payload.StrategyMetrics {
		model.StrategyMetrics[i] = &stores.StrategyMetric{
			MetricID:  payload.StrategyMetrics[i].MetricID,
			Weight:    payload.StrategyMetrics[i].Weight,
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}

		sumWeights += payload.StrategyMetrics[i].Weight
	}

	if len(payload.StrategyMetrics) > 0 && int(math.Round(sumWeights)) != 100 {
		return nil, ErrWeightsSumNot100
	}

	strategy, err := s.store.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return s.buildResp(ctx, strategy)
}

//nolint:gocyclo // keeping the field updates reads better than splitting it out
func (s *strategyService) Patch(ctx *gofr.Context, id int, payload *StrategyUpdate) (*Strategy, error) {
	strategy, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return nil, err
	}

	portfolio, err := s.portfolioStore.Retrieve(ctx, strategy.PortfolioID)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != payload.UserID {
		return nil, ErrForbidden
	}

	if payload.Name != "" {
		strategy.Name = payload.Name
	}

	if payload.RebalanceInterval != 0 {
		strategy.RebalanceInterval = payload.RebalanceInterval
	}

	if payload.NoOfHoldings != 0 {
		strategy.NoOfHoldings = payload.NoOfHoldings
	}

	if len(payload.StrategyMetrics) > 0 {
		strategy.StrategyMetrics = make([]*stores.StrategyMetric, len(payload.StrategyMetrics))
	}

	var sumWeights float64

	for i := range payload.StrategyMetrics {
		strategy.StrategyMetrics[i] = &stores.StrategyMetric{
			StrategyID: strategy.ID,
			MetricID:   payload.StrategyMetrics[i].MetricID,
			Weight:     payload.StrategyMetrics[i].Weight,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}

		sumWeights += payload.StrategyMetrics[i].Weight
	}

	if len(payload.StrategyMetrics) > 0 && int(math.Round(sumWeights)) != 100 {
		return nil, ErrWeightsSumNot100
	}

	strategy, err = s.store.Update(ctx, id, strategy)
	if err != nil {
		return nil, err
	}

	return s.buildResp(ctx, strategy)
}

func (s *strategyService) buildResp(ctx *gofr.Context, model *stores.Strategy) (*Strategy, error) {
	metricsByID, err := s.getMetricsMap(ctx)
	if err != nil {
		return nil, err
	}

	strategy := &Strategy{
		ID:                model.ID,
		PortfolioID:       model.PortfolioID,
		Name:              model.Name,
		RebalanceInterval: model.RebalanceInterval,
		NoOfHoldings:      model.NoOfHoldings,
		CreatedAt:         model.CreatedAt,
		UpdatedAt:         model.UpdatedAt,
		StrategyMetrics:   make([]*StrategyMetric, len(model.StrategyMetrics)),
	}

	for i, sm := range model.StrategyMetrics {
		m := metricsByID[model.StrategyMetrics[i].MetricID]
		if m == nil {
			ctx.Logger.Errorf("missing metric %d", model.StrategyMetrics[i].MetricID)
			return nil, ErrStrategyMetricNotFound
		}

		strategy.StrategyMetrics[i] = &StrategyMetric{
			ID:         sm.ID,
			StrategyID: sm.StrategyID,
			MetricID:   sm.MetricID,
			Name:       m.Name,
			Type:       m.Type,
			Period:     m.Period,
			Indicator:  m.Indicator,
			Weight:     sm.Weight,
			CreatedAt:  sm.CreatedAt,
			UpdatedAt:  sm.UpdatedAt,
		}
	}

	return strategy, nil
}

func (s *strategyService) getMetricsMap(ctx *gofr.Context) (map[int]*client.Metric, error) {
	var metricsMap = make(map[int]*client.Metric)

	metrics, err := s.securityServiceClient.GetMetrics(ctx)
	if err != nil {
		return nil, err
	}

	for i := range metrics {
		metricsMap[metrics[i].ID] = metrics[i]
	}

	return metricsMap, nil
}
