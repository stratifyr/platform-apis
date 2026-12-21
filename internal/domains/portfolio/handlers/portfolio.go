package handlers

import (
	"strconv"
	"time"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/http"
	"gofr.dev/pkg/gofr/http/response"

	"github.com/stratifyr/platform-apis/internal/domains/portfolio/services"
	"github.com/stratifyr/platform-apis/internal/middlewares"
)

type Portfolio struct {
	ID          int                 `json:"id"`
	UserID      int                 `json:"userId"`
	Name        string              `json:"name"`
	CashBalance float64             `json:"cashBalance"`
	Invested    float64             `json:"invested"`
	MarketValue float64             `json:"marketValue"`
	PL          float64             `json:"pl"`
	CreatedAt   string              `json:"createdAt"`
	UpdatedAt   string              `json:"updatedAt"`
	Universe    *PortfolioUniverse  `json:"universe"`
	Strategy    *PortfolioStrategy  `json:"strategy"`
	Holdings    []*PortfolioHolding `json:"holdings"`
}

type PortfolioUniverse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Size int    `json:"size"`
}

type PortfolioStrategy struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	RebalanceInterval int    `json:"rebalanceInterval"`
	NoOfHoldings      int    `json:"noOfHoldings"`
}

type PortfolioHolding struct {
	UniverseSecurityID int              `json:"universeSecurityId"`
	SecurityID         int              `json:"securityId"`
	Symbol             string           `json:"symbol"`
	Industry           string           `json:"industry"`
	Name               string           `json:"name"`
	Image              string           `json:"image"`
	LTP                float64          `json:"ltp"`
	PreviousClose      float64          `json:"previousClose"`
	ZRank              int              `json:"zRank"`
	ZScore             float64          `json:"zScore"`
	Quantity           *float64         `json:"quantity"`
	AveragePrice       *float64         `json:"averagePrice"`
	Exchange           string           `json:"exchange"`
	Currency           string           `json:"currency"`
	ForexRate          float64          `json:"forexRate"`
	IdealAllocation    float64          `json:"idealAllocation"`
	CurrentAllocation  float64          `json:"currentAllocation"`
	Invested           float64          `json:"invested"`
	MarketValue        float64          `json:"marketValue"`
	PL                 float64          `json:"pl"`
	Metrics            []*HoldingMetric `json:"metrics"`
	Suggestions        []*Suggestion    `json:"suggestions"`
}

type HoldingMetric struct {
	ID               int     `json:"id"`
	MetricID         int     `json:"metricId"`
	Name             string  `json:"name"`
	Type             string  `json:"type"`
	Weight           float64 `json:"weight"`
	Value            float64 `json:"value"`
	NormalizedValue  float64 `json:"normalizedValue"`
	ZNormalizedValue float64 `json:"zNormalizedValue"`
}

type Suggestion struct {
	Type          string `json:"type"`
	Quantity      int    `json:"quantity"`
	ReplacementID int    `json:"replacementId,omitempty"`
}

type PortfolioCreate struct {
	IndexID           int     `json:"indexId"`
	Name              string  `json:"name"`
	RebalanceInterval int     `json:"rebalanceInterval"`
	NoOfHoldings      int     `json:"noOfHoldings"`
	CashBalance       float64 `json:"cashBalance"`
	PopulateHoldings  bool    `json:"populateHoldings"`
}

type PortfolioUpdate struct {
	Name          string   `json:"name"`
	CashBalance   *float64 `json:"cashBalance"`
	AddFunds      float64  `json:"addFunds"`
	WithdrawFunds float64  `json:"withdrawFunds"`
}

type portfolioHandler struct {
	svc services.PortfolioService
}

func NewPortfolioHandler(svc services.PortfolioService) *portfolioHandler {
	return &portfolioHandler{svc: svc}
}

func (h *portfolioHandler) List(ctx *gofr.Context) (any, error) {
	filter := services.PortfolioFilter{
		UserID: middlewares.GetUserID(ctx),
	}

	portfolios, err := h.svc.List(ctx, &filter)
	if err != nil {
		return nil, err
	}

	var resp = make([]*Portfolio, len(portfolios))

	for i := range portfolios {
		resp[i] = new(Portfolio).FromModel(portfolios[i])
	}

	return response.Raw{Data: map[string]any{
		"data": resp,
	}}, nil
}

func (h *portfolioHandler) GetByID(ctx *gofr.Context) (any, error) {
	id, err := strconv.Atoi(ctx.PathParam("id"))
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"id"}}
	}

	portfolio, err := h.svc.GetByID(ctx, id, middlewares.GetUserID(ctx))
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Portfolio).FromModel(portfolio),
	}}, nil
}

func (h *portfolioHandler) Create(ctx *gofr.Context) (any, error) {
	var payload PortfolioCreate

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"request-body"}}
	}

	model := &services.PortfolioCreate{
		UserID:            middlewares.GetUserID(ctx),
		IndexID:           payload.IndexID,
		Name:              payload.Name,
		RebalanceInterval: payload.RebalanceInterval,
		NoOfHoldings:      payload.NoOfHoldings,
		CashBalance:       payload.CashBalance,
		PopulateHoldings:  payload.PopulateHoldings,
	}

	portfolio, err := h.svc.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Portfolio).FromModel(portfolio),
	}}, nil
}

func (h *portfolioHandler) Patch(ctx *gofr.Context) (any, error) {
	id, err := strconv.Atoi(ctx.PathParam("id"))
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"id"}}
	}

	var payload PortfolioUpdate

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"request-body"}}
	}

	model := &services.PortfolioUpdate{
		UserID:        middlewares.GetUserID(ctx),
		Name:          payload.Name,
		CashBalance:   payload.CashBalance,
		AddFunds:      payload.AddFunds,
		WithdrawFunds: payload.WithdrawFunds,
	}

	portfolio, err := h.svc.Patch(ctx, id, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Portfolio).FromModel(portfolio),
	}}, nil
}

func (h *portfolioHandler) Delete(ctx *gofr.Context) (any, error) {
	id, err := strconv.Atoi(ctx.PathParam("id"))
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"id"}}
	}

	err = h.svc.Delete(ctx, id, middlewares.GetUserID(ctx))
	if err != nil {
		return nil, err
	}

	return nil, nil
}

func (*Portfolio) FromModel(model *services.Portfolio) *Portfolio {
	resp := &Portfolio{
		ID:          model.ID,
		UserID:      model.UserID,
		Name:        model.Name,
		CashBalance: model.CashBalance,
		Invested:    model.Invested,
		MarketValue: model.MarketValue,
		PL:          model.PL,
		CreatedAt:   model.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   model.UpdatedAt.Format(time.RFC3339),
		Universe: &PortfolioUniverse{
			ID:   model.Universe.ID,
			Name: model.Universe.Name,
			Size: len(model.Universe.UniverseSecurities),
		},
		Strategy: &PortfolioStrategy{
			ID:                model.Strategy.ID,
			Name:              model.Strategy.Name,
			RebalanceInterval: model.Strategy.RebalanceInterval,
			NoOfHoldings:      model.Strategy.NoOfHoldings,
		},
		Holdings: make([]*PortfolioHolding, 0),
	}

	if model.Holdings == nil {
		return resp
	}

	strategyMetricsByID := make(map[int]*services.StrategyMetric, len(model.Strategy.StrategyMetrics))

	for _, sm := range model.Strategy.StrategyMetrics {
		strategyMetricsByID[sm.MetricID] = sm
	}

	resp.Holdings = make([]*PortfolioHolding, len(model.Holdings))

	for i, holding := range model.Holdings {
		resp.Holdings[i] = &PortfolioHolding{
			UniverseSecurityID: holding.ID,
			SecurityID:         holding.SecurityID,
			Symbol:             holding.Symbol,
			Industry:           holding.Industry,
			Name:               holding.Name,
			Image:              holding.Image,
			LTP:                holding.LTP,
			PreviousClose:      holding.PreviousClose,
			ZRank:              holding.ZRank,
			ZScore:             holding.ZScore,
			Quantity:           holding.Quantity,
			AveragePrice:       holding.AveragePrice,
			Exchange:           holding.Exchange,
			Currency:           holding.Currency,
			ForexRate:          holding.ForexRate,
			IdealAllocation:    model.Holdings[i].IdealAllocation,
			CurrentAllocation:  model.Holdings[i].CurrentAllocation,
			Invested:           model.Holdings[i].Invested,
			MarketValue:        model.Holdings[i].MarketValue,
			PL:                 model.Holdings[i].PL,
			Metrics:            nil,
			Suggestions:        nil,
		}

		if model.Holdings[i].Metrics != nil {
			resp.Holdings[i].Metrics = make([]*HoldingMetric, len(model.Holdings[i].Metrics))

			for j, metric := range model.Holdings[i].Metrics {
				holdingMetric := &HoldingMetric{
					ID:               metric.ID,
					MetricID:         metric.MetricID,
					Weight:           metric.Weight,
					Value:            metric.Value,
					NormalizedValue:  metric.NormalizedValue,
					ZNormalizedValue: metric.ZNormalizedValue,
				}

				if sm := strategyMetricsByID[metric.MetricID]; sm != nil {
					holdingMetric.Name = sm.Name
					holdingMetric.Type = sm.Type
				}

				resp.Holdings[i].Metrics[j] = holdingMetric
			}
		}

		if model.Holdings[i].Suggestions != nil {
			resp.Holdings[i].Suggestions = make([]*Suggestion, len(model.Holdings[i].Suggestions))

			for j, suggestion := range model.Holdings[i].Suggestions {
				resp.Holdings[i].Suggestions[j] = &Suggestion{
					Type:          suggestion.Type,
					Quantity:      suggestion.Quantity,
					ReplacementID: suggestion.ReplacementID,
				}
			}
		}
	}

	return resp
}
