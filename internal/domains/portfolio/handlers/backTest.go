package handlers

import (
	"fmt"
	"time"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/http"
	"gofr.dev/pkg/gofr/http/response"

	"github.com/stratifyr/platform-apis/internal/domains/portfolio/services"
	"github.com/stratifyr/platform-apis/internal/middlewares"
)

type BackTest struct {
	StartDate   string       `json:"startDate"`
	EndDate     string       `json:"endDate"`
	Trades      int          `json:"trades"`
	TradeDays   int          `json:"tradeDays"`
	STT         string       `json:"stt"`
	CashBalance string       `json:"cashBalance"`
	Investment  string       `json:"investment"`
	Value       string       `json:"value"`
	PL          string       `json:"pl"`
	NAV         string       `json:"nav"`
	BenchMarks  []*BenchMark `json:"benchMarks"`
	Snapshots   []*Snapshot  `json:"snapshots"`
}

type Snapshot struct {
	Date        string       `json:"date"`
	CashBalance string       `json:"cashBalance"`
	STT         string       `json:"stt"`
	Invested    string       `json:"invested"`
	Value       string       `json:"value"`
	PL          string       `json:"pl"`
	NAV         string       `json:"nav"`
	BenchMarks  []*BenchMark `json:"benchMarks"`
}

type BenchMark struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	PL    string `json:"pl"`
	NAV   string `json:"nav"`
}

type BackTestCreate struct {
	PortfolioID int    `json:"portfolioId"`
	Buffer      int    `json:"buffer"`
	StartDate   string `json:"startDate"`
	EndDate     string `json:"endDate"`
}

type backTestHandler struct {
	svc services.BackTestService
}

func NewBackTestHandler(backTestService services.BackTestService) *backTestHandler {
	return &backTestHandler{svc: backTestService}
}

func (h *backTestHandler) Create(ctx *gofr.Context) (any, error) {
	var payload BackTestCreate

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"request-body"}}
	}

	startDate, err := time.Parse(time.DateOnly, payload.StartDate)
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"startDate"}}
	}

	endDate, err := time.Parse(time.DateOnly, payload.EndDate)
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"endDate"}}
	}

	model := &services.BackTestCreate{
		UserID:      middlewares.GetUserID(ctx),
		PortfolioID: payload.PortfolioID,
		Buffer:      payload.Buffer,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	backtest, err := h.svc.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(BackTest).FromModel(backtest),
	}}, nil
}

func (h *backTestHandler) Download(ctx *gofr.Context) (any, error) {
	var payload BackTestCreate

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"request-body"}}
	}

	startDate, err := time.Parse(time.DateOnly, payload.StartDate)
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"startDate"}}
	}

	endDate, err := time.Parse(time.DateOnly, payload.EndDate)
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"endDate"}}
	}

	model := &services.BackTestCreate{
		UserID:      middlewares.GetUserID(ctx),
		PortfolioID: payload.PortfolioID,
		Buffer:      payload.Buffer,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	file, err := h.svc.Download(ctx, model)
	if err != nil {
		return nil, err
	}

	return *file, nil
}

func (*BackTest) FromModel(model *services.BackTest) *BackTest {
	resp := &BackTest{
		StartDate:   model.StartDate.Format(time.DateOnly),
		EndDate:     model.EndDate.Format(time.DateOnly),
		Trades:      model.Trades,
		TradeDays:   model.TradeDays,
		Investment:  fmt.Sprintf("%0.2f", model.Investment),
		STT:         fmt.Sprintf("%0.2f", model.STT),
		CashBalance: fmt.Sprintf("%0.2f", model.CashBalance),
		Value:       fmt.Sprintf("%0.2f", model.Value),
		PL:          fmt.Sprintf("%0.2f", model.PL),
		NAV:         fmt.Sprintf("%0.2f", model.NAV),
		BenchMarks:  make([]*BenchMark, len(model.BenchMarks)),
		Snapshots:   make([]*Snapshot, len(model.Snapshots)),
	}

	for i := range model.BenchMarks {
		resp.BenchMarks[i] = &BenchMark{
			Name:  model.BenchMarks[i].Name,
			Value: fmt.Sprintf("%0.2f", model.BenchMarks[i].Value),
			PL:    fmt.Sprintf("%0.2f", model.BenchMarks[i].PL),
			NAV:   fmt.Sprintf("%0.2f", model.BenchMarks[i].NAV),
		}
	}

	for i := range model.Snapshots {
		resp.Snapshots[i] = &Snapshot{
			Date:        model.Snapshots[i].Date.Format(time.DateOnly),
			CashBalance: fmt.Sprintf("%0.2f", model.Snapshots[i].CashBalance),
			STT:         fmt.Sprintf("%0.2f", model.Snapshots[i].STT),
			Invested:    fmt.Sprintf("%0.2f", model.Snapshots[i].Invested),
			Value:       fmt.Sprintf("%0.2f", model.Snapshots[i].Value),
			PL:          fmt.Sprintf("%0.2f", model.Snapshots[i].PL),
			NAV:         fmt.Sprintf("%0.2f", model.Snapshots[i].NAV),
			BenchMarks:  make([]*BenchMark, len(model.Snapshots[i].BenchMarks)),
		}

		for j := range model.Snapshots[i].BenchMarks {
			resp.Snapshots[i].BenchMarks[j] = &BenchMark{
				Name:  model.Snapshots[i].BenchMarks[j].Name,
				Value: fmt.Sprintf("%0.2f", model.Snapshots[i].BenchMarks[j].Value),
				PL:    fmt.Sprintf("%0.2f", model.Snapshots[i].BenchMarks[j].PL),
				NAV:   fmt.Sprintf("%0.2f", model.Snapshots[i].BenchMarks[j].NAV),
			}
		}
	}

	return resp
}
