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

type Strategy struct {
	ID                int               `json:"id"`
	PortfolioID       int               `json:"portfolioId"`
	Name              string            `json:"name"`
	RebalanceInterval int               `json:"rebalanceInterval"`
	NoOfHoldings      int               `json:"noOfHoldings"`
	CreatedAt         string            `json:"createdAt"`
	UpdatedAt         string            `json:"updatedAt"`
	StrategyMetrics   []*StrategyMetric `json:"strategyMetrics"`
}

type StrategyMetric struct {
	ID        int     `json:"id"`
	MetricID  int     `json:"metricId"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	Period    int     `json:"period"`
	Indicator string  `json:"indicator"`
	Weight    float64 `json:"weight"`
}

type StrategyUpdate struct {
	Name              string `json:"name"`
	RebalanceInterval int    `json:"rebalanceInterval"`
	NoOfHoldings      int    `json:"noOfHoldings"`
	StrategyMetrics   []*struct {
		MetricID int     `json:"metricId"`
		Weight   float64 `json:"weight"`
	} `json:"strategyMetrics"`
}

type strategyHandler struct {
	svc services.StrategyService
}

func NewStrategyHandler(svc services.StrategyService) *strategyHandler {
	return &strategyHandler{svc: svc}
}

func (h *strategyHandler) GetByPortfolioID(ctx *gofr.Context) (any, error) {
	portfolioID, err := strconv.Atoi(ctx.PathParam("id"))
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"id"}}
	}

	strategy, err := h.svc.GetByPortfolioID(ctx, portfolioID, middlewares.GetUserID(ctx))
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Strategy).FromModel(strategy),
	}}, nil
}

func (h *strategyHandler) Patch(ctx *gofr.Context) (any, error) {
	id, err := strconv.Atoi(ctx.PathParam("id"))
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"id"}}
	}

	var payload StrategyUpdate

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"request-body"}}
	}

	model := &services.StrategyUpdate{
		UserID:            middlewares.GetUserID(ctx),
		Name:              payload.Name,
		RebalanceInterval: payload.RebalanceInterval,
		NoOfHoldings:      payload.NoOfHoldings,
		StrategyMetrics:   nil,
	}

	if len(payload.StrategyMetrics) > 0 {
		model.StrategyMetrics = make([]*struct {
			MetricID int
			Weight   float64
		}, len(payload.StrategyMetrics))
	}

	for i := range payload.StrategyMetrics {
		model.StrategyMetrics[i] = &struct {
			MetricID int
			Weight   float64
		}{MetricID: payload.StrategyMetrics[i].MetricID, Weight: payload.StrategyMetrics[i].Weight}
	}

	strategy, err := h.svc.Patch(ctx, id, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Strategy).FromModel(strategy),
	}}, nil
}

func (*Strategy) FromModel(model *services.Strategy) *Strategy {
	resp := &Strategy{
		ID:                model.ID,
		PortfolioID:       model.PortfolioID,
		Name:              model.Name,
		RebalanceInterval: model.RebalanceInterval,
		NoOfHoldings:      model.NoOfHoldings,
		CreatedAt:         model.CreatedAt.Format(time.RFC3339),
		UpdatedAt:         model.UpdatedAt.Format(time.RFC3339),
		StrategyMetrics:   make([]*StrategyMetric, len(model.StrategyMetrics)),
	}

	for i := range model.StrategyMetrics {
		resp.StrategyMetrics[i] = &StrategyMetric{
			ID:        model.StrategyMetrics[i].ID,
			MetricID:  model.StrategyMetrics[i].MetricID,
			Name:      model.StrategyMetrics[i].Name,
			Type:      model.StrategyMetrics[i].Type,
			Period:    model.StrategyMetrics[i].Period,
			Indicator: model.StrategyMetrics[i].Indicator,
			Weight:    model.StrategyMetrics[i].Weight,
		}
	}

	return resp
}
