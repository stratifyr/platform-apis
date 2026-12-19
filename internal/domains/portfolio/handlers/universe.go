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

type Universe struct {
	ID                 int                 `json:"id"`
	PortfolioID        int                 `json:"portfolioId"`
	Name               string              `json:"name"`
	CreatedAt          string              `json:"createdAt"`
	UpdatedAt          string              `json:"updatedAt"`
	UniverseSecurities []*UniverseSecurity `json:"universeSecurities"`
}

type UniverseUpdate struct {
	Name string `json:"name"`
}

type universeHandler struct {
	svc services.UniverseService
}

func NewUniverseHandler(svc services.UniverseService) *universeHandler {
	return &universeHandler{svc: svc}
}

func (h *universeHandler) GetByPortfolioID(ctx *gofr.Context) (any, error) {
	portfolioID, err := strconv.Atoi(ctx.PathParam("id"))
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"id"}}
	}

	universe, err := h.svc.GetByPortfolioID(ctx, portfolioID, middlewares.GetUserID(ctx))
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Universe).FromModel(universe),
	}}, nil
}

func (h *universeHandler) Patch(ctx *gofr.Context) (any, error) {
	id, err := strconv.Atoi(ctx.PathParam("id"))
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"id"}}
	}

	var payload UniverseUpdate

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"request-body"}}
	}

	model := &services.UniverseUpdate{
		UserID: middlewares.GetUserID(ctx),
		Name:   payload.Name,
	}

	universe, err := h.svc.Patch(ctx, id, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Universe).FromModel(universe),
	}}, nil
}

func (*Universe) FromModel(model *services.Universe) *Universe {
	resp := &Universe{
		ID:                 model.ID,
		PortfolioID:        model.PortfolioID,
		Name:               model.Name,
		CreatedAt:          model.CreatedAt.Format(time.RFC3339),
		UpdatedAt:          model.UpdatedAt.Format(time.RFC3339),
		UniverseSecurities: make([]*UniverseSecurity, 0),
	}

	if model.UniverseSecurities == nil {
		return resp
	}

	resp.UniverseSecurities = make([]*UniverseSecurity, len(model.UniverseSecurities))

	for i, us := range model.UniverseSecurities {
		resp.UniverseSecurities[i] = &UniverseSecurity{
			ID:            us.ID,
			UniverseID:    us.UniverseID,
			SecurityID:    us.SecurityID,
			Symbol:        us.Symbol,
			Industry:      us.Industry,
			Name:          us.Name,
			Image:         us.Image,
			LTP:           us.LTP,
			PreviousClose: us.PreviousClose,
			ZRank:         us.ZRank,
			ZScore:        us.ZScore,
			Quantity:      us.Quantity,
			AveragePrice:  us.AveragePrice,
			Exchange:      us.Exchange,
			Currency:      us.Currency,
			ForexRate:     us.ForexRate,
			CreatedAt:     us.CreatedAt.Format(time.RFC3339),
			UpdatedAt:     us.UpdatedAt.Format(time.RFC3339),
			Metrics:       nil,
		}

		if us.Metrics == nil {
			return resp
		}

		resp.UniverseSecurities[i].Metrics = make([]*UniverseMetric, len(us.Metrics))

		for j, m := range us.Metrics {
			resp.UniverseSecurities[i].Metrics[j] = &UniverseMetric{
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
	}

	return resp
}
