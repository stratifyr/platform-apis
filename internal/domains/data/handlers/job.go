package handlers

import (
	"slices"
	"strconv"
	"time"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/http"
	"gofr.dev/pkg/gofr/http/response"

	"github.com/stratifyr/platform-apis/internal/domains/data/services"
)

type Job struct {
	ID        int    `json:"id"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	Logs      *Logs  `json:"logs"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type Logs struct {
	Job     string            `json:"job"`
	Meta    map[string]string `json:"meta"`
	Success []string          `json:"success"`
	Errors  []string          `json:"errors"`
}

type JobCreate struct {
	Type string `json:"type"`
}

type JobUpdate struct {
	Status string `json:"status"`
	Logs   *Logs  `json:"logs"`
}

type jobHandler struct {
	svc services.JobService
}

func NewJobHandler(svc services.JobService) *jobHandler {
	return &jobHandler{svc: svc}
}

//nolint:gocyclo // handler logic is inherently complex
func (h *jobHandler) List(ctx *gofr.Context) (any, error) {
	var (
		filter services.JobFilter
		err    error
	)

	if ctx.Param("status") != "" {
		filter.Status = ctx.Param("status")

		if !slices.Contains([]string{"CREATED", "COMPLETED", "FAILED"}, filter.Status) {
			return nil, http.ErrorInvalidParam{Params: []string{"status"}}
		}
	}

	page := 1
	if ctx.Param("page") != "" {
		page, err = strconv.Atoi(ctx.Param("page"))
		if err != nil || page < 1 {
			return nil, http.ErrorInvalidParam{Params: []string{"page"}}
		}
	}

	perPage := 20
	if ctx.Param("perPage") != "" {
		perPage, err = strconv.Atoi(ctx.Param("perPage"))
		if err != nil || perPage < 1 || perPage > 1000 {
			return nil, http.ErrorInvalidParam{Params: []string{"perPage"}}
		}
	}

	jobs, count, err := h.svc.List(ctx, &filter, page, perPage)
	if err != nil {
		return nil, err
	}

	var resp = make([]*Job, len(jobs))

	for i := range jobs {
		resp[i] = new(Job).FromModel(jobs[i])
	}

	return response.Raw{Data: map[string]any{
		"data": resp,
		"meta": map[string]any{
			"page":    page,
			"perPage": perPage,
			"total":   count,
		},
	}}, nil
}

func (h *jobHandler) Create(ctx *gofr.Context) (any, error) {
	var payload JobCreate

	if err := ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"request-body"}}
	}

	model := &services.JobCreate{
		Type: payload.Type,
	}

	job, err := h.svc.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Job).FromModel(job),
	}}, nil
}

func (h *jobHandler) Patch(ctx *gofr.Context) (any, error) {
	id, err := strconv.Atoi(ctx.PathParam("id"))
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"id"}}
	}

	var payload JobUpdate

	if err = ctx.Bind(&payload); err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"request-body"}}
	}

	var logs *services.Logs

	if payload.Logs != nil {
		logs = &services.Logs{
			Job:     payload.Logs.Job,
			Meta:    payload.Logs.Meta,
			Success: payload.Logs.Success,
			Errors:  payload.Logs.Errors,
		}
	}

	model := &services.JobUpdate{
		Status: payload.Status,
		Logs:   logs,
	}

	job, err := h.svc.Patch(ctx, id, model)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: map[string]any{
		"data": new(Job).FromModel(job),
	}}, nil
}

func (h *jobHandler) Delete(ctx *gofr.Context) (any, error) {
	id, err := strconv.Atoi(ctx.PathParam("id"))
	if err != nil {
		return nil, http.ErrorInvalidParam{Params: []string{"id"}}
	}

	err = h.svc.Delete(ctx, id)
	if err != nil {
		return nil, err
	}

	return nil, nil
}

func (*Job) FromModel(model *services.Job) *Job {
	var logs *Logs

	if model.Logs != nil {
		logs = &Logs{
			Job:     model.Logs.Job,
			Meta:    model.Logs.Meta,
			Success: model.Logs.Success,
			Errors:  model.Logs.Errors,
		}
	}

	resp := &Job{
		ID:        model.ID,
		Type:      model.Type.String(),
		Status:    model.Status,
		Logs:      logs,
		CreatedAt: model.CreatedAt.Format(time.RFC3339),
		UpdatedAt: model.UpdatedAt.Format(time.RFC3339),
	}

	return resp
}
