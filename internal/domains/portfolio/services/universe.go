package services

import (
	"slices"
	"time"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/portfolio/stores"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type UniverseService interface {
	GetByPortfolioID(ctx *gofr.Context, portfolioID, userID int) (*Universe, error)
	GetByID(ctx *gofr.Context, id, userID int) (*Universe, error)
	Create(ctx *gofr.Context, payload *UniverseCreate) (*Universe, error)
	Patch(ctx *gofr.Context, id int, payload *UniverseUpdate) (*Universe, error)
}

type Universe struct {
	ID                 int
	PortfolioID        int
	Name               string
	CreatedAt          time.Time
	UpdatedAt          time.Time
	UniverseSecurities []*UniverseSecurity
}

type UniverseCreate struct {
	UserID      int
	PortfolioID int
	Name        string
	SecurityIDs []int
}

type UniverseUpdate struct {
	UserID int
	Name   string
}

type universeService struct {
	securityServiceClient client.SecurityClient
	portfolioStore        stores.PortfolioStore
	strategyStore         stores.StrategyStore
	store                 stores.UniverseStore
}

func NewUniverseService(securityServiceClient client.SecurityClient, portfolioStore stores.PortfolioStore,
	strategyStore stores.StrategyStore, store stores.UniverseStore) *universeService {
	return &universeService{
		securityServiceClient: securityServiceClient,
		portfolioStore:        portfolioStore,
		strategyStore:         strategyStore,
		store:                 store,
	}
}

func (s *universeService) GetByPortfolioID(ctx *gofr.Context, portfolioID, userID int) (*Universe, error) {
	portfolio, err := s.portfolioStore.Retrieve(ctx, portfolioID)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != userID {
		return nil, ErrForbidden
	}

	filter := &stores.UniverseFilter{
		PortfolioIDs: []int{portfolioID},
	}

	universes, err := s.store.Index(ctx, filter, 1, 0)
	if err != nil {
		return nil, err
	}

	if len(universes) == 0 {
		return nil, ErrPortfolioUniverseNotFound
	}

	return s.buildResp(ctx, universes[0])
}

func (s *universeService) GetByID(ctx *gofr.Context, id, userID int) (*Universe, error) {
	universe, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return nil, err
	}

	portfolio, err := s.portfolioStore.Retrieve(ctx, universe.PortfolioID)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != userID {
		return nil, ErrForbidden
	}

	return s.buildResp(ctx, universe)
}

func (s *universeService) Create(ctx *gofr.Context, payload *UniverseCreate) (*Universe, error) {
	portfolio, err := s.portfolioStore.Retrieve(ctx, payload.PortfolioID)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != payload.UserID {
		return nil, ErrForbidden
	}

	model := &stores.Universe{
		PortfolioID:        payload.PortfolioID,
		Name:               payload.Name,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
		UniverseSecurities: make([]*stores.UniverseSecurity, len(payload.SecurityIDs)),
	}

	for i, securityID := range payload.SecurityIDs {
		model.UniverseSecurities[i] = &stores.UniverseSecurity{
			SecurityID:   securityID,
			Quantity:     nil,
			AveragePrice: nil,
			CreatedAt:    time.Now().UTC(),
			UpdatedAt:    time.Now().UTC(),
		}
	}

	universe, err := s.store.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return s.buildResp(ctx, universe)
}

func (s *universeService) Patch(ctx *gofr.Context, id int, payload *UniverseUpdate) (*Universe, error) {
	oldUniverse, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return nil, err
	}

	portfolio, err := s.portfolioStore.Retrieve(ctx, oldUniverse.PortfolioID)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != payload.UserID {
		return nil, ErrForbidden
	}

	newUniverse := *oldUniverse

	if payload.Name != "" {
		newUniverse.Name = payload.Name
	}

	universe, err := s.store.Update(ctx, id, &newUniverse)
	if err != nil {
		return nil, err
	}

	return s.buildResp(ctx, universe)
}

func (s *universeService) buildResp(ctx *gofr.Context, model *stores.Universe) (*Universe, error) {
	securitiesByID, err := s.getSecuritiesMap(ctx)
	if err != nil {
		return nil, err
	}

	metricsByID, err := s.getMetricsMap(ctx)
	if err != nil {
		return nil, err
	}

	strategyMetricsByID, err := s.getStrategyMetricsMap(ctx, model.PortfolioID)
	if err != nil {
		return nil, err
	}

	resp := &Universe{
		ID:                 model.ID,
		PortfolioID:        model.PortfolioID,
		Name:               model.Name,
		CreatedAt:          model.CreatedAt,
		UpdatedAt:          model.UpdatedAt,
		UniverseSecurities: nil,
	}

	s.bindSecurityDetails(model, securitiesByID, metricsByID, resp)
	s.filterAndBindStrategyMetricDetails(strategyMetricsByID, resp)
	computeAndFillZValues(resp)
	sortUniverseSecuritiesByZScore(resp)

	return resp, nil
}

func (s *universeService) getSecuritiesMap(ctx *gofr.Context) (map[int]*client.Security, error) {
	var securitiesMap = make(map[int]*client.Security)

	securities, err := s.securityServiceClient.GetSecurities(ctx)
	if err != nil {
		return nil, err
	}

	for i := range securities {
		securitiesMap[securities[i].ID] = securities[i]
	}

	return securitiesMap, nil
}

func (s *universeService) getMetricsMap(ctx *gofr.Context) (map[int]*client.Metric, error) {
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

func (s *universeService) getStrategyMetricsMap(ctx *gofr.Context, portfolioID int) (map[int]*stores.StrategyMetric, error) {
	strategies, err := s.strategyStore.Index(ctx, &stores.StrategyFilter{PortfolioIDs: []int{portfolioID}}, 0, 0)
	if err != nil {
		return nil, err
	}

	if len(strategies) < 1 {
		return nil, ErrPortfolioStrategyNotFound
	}

	strategyMetrics := strategies[0].StrategyMetrics

	var strategyMetricsByMetricID = make(map[int]*stores.StrategyMetric)

	for i := range strategyMetrics {
		strategyMetricsByMetricID[strategyMetrics[i].MetricID] = strategyMetrics[i]
	}

	return strategyMetricsByMetricID, nil
}

func (*universeService) bindSecurityDetails(model *stores.Universe,
	securitiesByID map[int]*client.Security, metricsByID map[int]*client.Metric, universe *Universe) {
	if len(model.UniverseSecurities) == 0 {
		return
	}

	universe.UniverseSecurities = make([]*UniverseSecurity, 0, len(model.UniverseSecurities))

	for _, us := range model.UniverseSecurities {
		security, ok := securitiesByID[us.SecurityID]
		if !ok {
			// todo: A security can vanish from an index after a rebalance, so it is no longer part of the
			// universe response. Return nil for now; later this should surface a placeholder entry
			// (e.g. symbol "????") so the user can see the missing security and take action.
			continue
		}

		universeSecurity := &UniverseSecurity{
			ID:            us.ID,
			UniverseID:    us.UniverseID,
			SecurityID:    us.SecurityID,
			Symbol:        security.Symbol,
			Industry:      security.Industry,
			Name:          security.Name,
			Image:         security.Image,
			LTP:           security.LTP,
			PreviousClose: security.PreviousClose,
			ZRank:         0,
			ZScore:        0,
			Quantity:      us.Quantity,
			AveragePrice:  us.AveragePrice,
			Exchange:      security.Exchange,
			Currency:      security.Currency,
			ForexRate:     security.ForexRate,
			CreatedAt:     us.CreatedAt,
			UpdatedAt:     us.UpdatedAt,
			Metrics:       nil,
		}

		if security.MarketData != nil && security.MarketData.Metrics != nil {
			universeSecurity.Metrics = make([]*Metric, len(security.MarketData.Metrics))

			for j, m := range security.MarketData.Metrics {
				metric := metricsByID[m.ID]

				universeSecurity.Metrics[j] = &Metric{
					ID:               0,
					MetricID:         metric.ID,
					Name:             metric.Name,
					Type:             metric.Type,
					Weight:           0,
					Value:            m.Value,
					NormalizedValue:  m.NormalizedValue,
					ZNormalizedValue: 0,
				}
			}
		}

		universe.UniverseSecurities = append(universe.UniverseSecurities, universeSecurity)
	}
}

func (*universeService) filterAndBindStrategyMetricDetails(metricsByID map[int]*stores.StrategyMetric, resp *Universe) {
	for i := range resp.UniverseSecurities {
		filteredMetrics := make([]*Metric, 0, len(metricsByID))

		for _, sm := range resp.UniverseSecurities[i].Metrics {
			m, ok := metricsByID[sm.MetricID]
			if !ok {
				continue
			}

			filteredMetrics = append(filteredMetrics, &Metric{
				ID:               m.ID,
				MetricID:         sm.MetricID,
				Name:             sm.Name,
				Type:             sm.Type,
				Weight:           m.Weight,
				Value:            sm.Value,
				NormalizedValue:  sm.NormalizedValue,
				ZNormalizedValue: 0,
			})
		}

		resp.UniverseSecurities[i].Metrics = filteredMetrics
	}
}

type MetricExtremes struct {
	minValues map[int]float64
	maxValues map[int]float64
}

func computeAndFillZValues(universe *Universe) {
	if universe == nil || len(universe.UniverseSecurities) == 0 {
		return
	}

	extremes := computeMetricExtremes(universe.UniverseSecurities)

	for _, security := range universe.UniverseSecurities {
		if security == nil {
			continue
		}

		if len(security.Metrics) == 0 {
			security.ZScore = 0
			continue
		}

		var zScore float64

		for _, metric := range security.Metrics {
			if metric == nil {
				continue
			}

			minVal := extremes.minValues[metric.ID]
			maxVal := extremes.maxValues[metric.ID]

			if maxVal == minVal {
				metric.ZNormalizedValue = 0.5
			} else {
				metric.ZNormalizedValue =
					(metric.NormalizedValue - minVal) / (maxVal - minVal)
			}

			zScore += metric.Weight * metric.ZNormalizedValue
		}

		security.ZScore = zScore / 100
	}
}

func computeMetricExtremes(securities []*UniverseSecurity) MetricExtremes {
	extremes := MetricExtremes{
		minValues: make(map[int]float64),
		maxValues: make(map[int]float64),
	}

	initialized := make(map[int]bool)

	for _, security := range securities {
		if security == nil || len(security.Metrics) == 0 {
			continue
		}

		for _, metric := range security.Metrics {
			if metric == nil {
				continue
			}

			metricID := metric.ID
			value := metric.NormalizedValue

			if !initialized[metricID] {
				extremes.minValues[metricID] = value
				extremes.maxValues[metricID] = value
				initialized[metricID] = true

				continue
			}

			if value < extremes.minValues[metricID] {
				extremes.minValues[metricID] = value
			}

			if value > extremes.maxValues[metricID] {
				extremes.maxValues[metricID] = value
			}
		}
	}

	return extremes
}

func sortUniverseSecuritiesByZScore(universe *Universe) {
	slices.SortStableFunc(universe.UniverseSecurities, func(a, b *UniverseSecurity) int {
		if a.ZScore == b.ZScore {
			return 0
		}

		if a.ZScore < b.ZScore {
			return 1
		}

		return -1
	})

	for i := range universe.UniverseSecurities {
		universe.UniverseSecurities[i].ZRank = i + 1
	}
}

func (u *Universe) rebuildForMarketData(securitiesMarketData map[int]*client.MarketData) *Universe {
	resp := &Universe{
		ID:                 u.ID,
		PortfolioID:        u.PortfolioID,
		Name:               u.Name,
		CreatedAt:          u.CreatedAt,
		UpdatedAt:          u.UpdatedAt,
		UniverseSecurities: make([]*UniverseSecurity, 0, len(u.UniverseSecurities)),
	}

	for _, us := range u.UniverseSecurities {
		built := *us
		built.ZRank = 0
		built.ZScore = 0
		built.Metrics = nil

		marketData := securitiesMarketData[us.SecurityID]
		if marketData != nil {
			built.Metrics = bindMarketDateMetrics(us.Metrics, marketData)
		}

		resp.UniverseSecurities = append(resp.UniverseSecurities, &built)
	}

	computeAndFillZValues(resp)
	sortUniverseSecuritiesByZScore(resp)

	return resp
}

func bindMarketDateMetrics(baseMetrics []*Metric, marketData *client.MarketData) []*Metric {
	valuesByMetricID := make(map[int]*client.MarketDataMetric, len(marketData.Metrics))
	for _, m := range marketData.Metrics {
		valuesByMetricID[m.ID] = m
	}

	metrics := make([]*Metric, 0, len(baseMetrics))

	for _, bm := range baseMetrics {
		md, ok := valuesByMetricID[bm.MetricID]
		if !ok {
			continue
		}

		m := *bm
		m.Value = md.Value
		m.NormalizedValue = md.NormalizedValue
		m.ZNormalizedValue = 0

		metrics = append(metrics, &m)
	}

	return metrics
}
