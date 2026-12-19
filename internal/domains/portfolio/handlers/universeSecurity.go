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

type UniverseSecurity struct {
	ID            int               `json:"id"`
	UniverseID    int               `json:"universeId"`
	SecurityID    int               `json:"securityId"`
	Symbol        string            `json:"symbol"`
	Industry      string            `json:"industry"`
	Name          string            `json:"name"`
	Image         string            `json:"image"`
	LTP           float64           `json:"ltp"`
	PreviousClose float64           `json:"previousClose"`
	ZRank         int               `json:"zRank"`
	ZScore        float64           `json:"zScore"`
	Quantity      *float64          `json:"quantity"`
	AveragePrice  *float64          `json:"averagePrice"`
	Exchange      string            `json:"exchange"`
	Currency      string            `json:"currency"`
	ForexRate     float64           `json:"forexRate"`
	CreatedAt     string            `json:"createdAt"`
	UpdatedAt     string            `json:"updatedAt"`
	Metrics       []*UniverseMetric `json:"metrics"`
}

type UniverseMetric struct {
	ID               int     `json:"id"`
	MetricID         int     `json:"metricId"`
	Name             string  `json:"name"`
	Type             string  `json:"type"`
	Weight           float64 `json:"weight"`
	Value            float64 `json:"value"`
	NormalizedValue  float64 `json:"normalizedValue"`
	ZNormalizedValue float64 `json:"zNormalizedValue"`
}

type UniverseSecurityCreate struct {
	UniverseID   int      `json:"universeId"`
	SecurityID   int      `json:"securityId"`
	Quantity     *float64 `json:"quantity"`
	AveragePrice *float64 `json:"averagePrice"`
}

type UniverseSecurityUpdate struct {
	Quantity         *float64 `json:"quantity"`
	AveragePrice     *float64 `json:"averagePrice"`
	RemoveHolding    bool     `json:"removeHolding"`
	BuyQty           float64  `json:"buyQty"`
	BuyPrice         float64  `json:"buyPrice"`
	SellQty          float64  `json:"sellQty"`
	SellPrice        float64  `json:"sellPrice"`
	ExitPrice        float64  `json:"exitPrice"`
	ReplacementID    int      `json:"replacementId"`
	ReplacementQty   float64  `json:"replacementQty"`
	ReplacementPrice float64  `json:"replacementPrice"`
}

type universeSecurityHandler struct {
	svc services.UniverseSecurityService
}

func NewUniverseSecurityHandler(svc services.UniverseSecurityService) *universeSecurityHandler {
	return &universeSecurityHandler{svc: svc}
}

func (h *universeSecurityHandler) Create(ctx *gofr.Context) (any, error) {
	var payload UniverseSecurityCreate

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"request-body"}}
	}

	model := &services.UniverseSecurityCreate{
		UserID:       middlewares.GetUserID(ctx),
		UniverseID:   payload.UniverseID,
		SecurityID:   payload.SecurityID,
		Quantity:     payload.Quantity,
		AveragePrice: payload.AveragePrice,
	}

	universeSecurity, err := h.svc.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(UniverseSecurity).FromModel(universeSecurity),
	}}, nil
}

func (h *universeSecurityHandler) Patch(ctx *gofr.Context) (any, error) {
	id, err := strconv.Atoi(ctx.PathParam("id"))
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"id"}}
	}

	var payload UniverseSecurityUpdate

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"request-body"}}
	}

	model := &services.UniverseSecurityUpdate{
		UserID:           middlewares.GetUserID(ctx),
		Quantity:         payload.Quantity,
		AveragePrice:     payload.AveragePrice,
		RemoveHolding:    payload.RemoveHolding,
		BuyQty:           payload.BuyQty,
		BuyPrice:         payload.BuyPrice,
		SellQty:          payload.SellQty,
		SellPrice:        payload.SellPrice,
		ExitPrice:        payload.ExitPrice,
		ReplacementID:    payload.ReplacementID,
		ReplacementQty:   payload.ReplacementQty,
		ReplacementPrice: payload.ReplacementPrice,
	}

	universeSecurity, err := h.svc.Patch(ctx, id, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(UniverseSecurity).FromModel(universeSecurity),
	}}, nil
}

func (h *universeSecurityHandler) Delete(ctx *gofr.Context) (any, error) {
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

func (*UniverseSecurity) FromModel(model *services.UniverseSecurity) *UniverseSecurity {
	resp := &UniverseSecurity{
		ID:            model.ID,
		UniverseID:    model.UniverseID,
		SecurityID:    model.SecurityID,
		Symbol:        model.Symbol,
		Industry:      model.Industry,
		Name:          model.Name,
		Image:         model.Image,
		LTP:           model.LTP,
		PreviousClose: model.PreviousClose,
		ZRank:         model.ZRank,
		ZScore:        model.ZScore,
		Quantity:      model.Quantity,
		AveragePrice:  model.AveragePrice,
		Exchange:      model.Exchange,
		Currency:      model.Currency,
		ForexRate:     model.ForexRate,
		CreatedAt:     model.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     model.UpdatedAt.Format(time.RFC3339),
		Metrics:       nil,
	}

	if model.Metrics == nil {
		return resp
	}

	resp.Metrics = make([]*UniverseMetric, len(model.Metrics))

	for i, m := range model.Metrics {
		resp.Metrics[i] = &UniverseMetric{
			ID:               m.ID,
			MetricID:         m.MetricID,
			Name:             m.Name,
			Type:             m.Type,
			Weight:           m.Weight,
			Value:            m.Value,
			NormalizedValue:  m.NormalizedValue,
			ZNormalizedValue: m.ZNormalizedValue,
		}
	}

	return resp
}
