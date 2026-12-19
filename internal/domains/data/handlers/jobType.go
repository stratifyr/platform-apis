package handlers

import (
	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/http/response"

	"github.com/stratifyr/platform-apis/internal/domains/data/services"
)

type jobTypeHandler struct {
	svc services.JobTypeService
}

func NewJobTypeHandler(svc services.JobTypeService) *jobTypeHandler {
	return &jobTypeHandler{svc: svc}
}

func (h *jobTypeHandler) List(ctx *gofr.Context) (any, error) {
	jobTypes := h.svc.List(ctx)

	resp := make([]string, len(jobTypes))

	for i := range jobTypes {
		resp[i] = jobTypes[i].String()
	}

	return response.Raw{Data: map[string]any{
		"data": resp,
	}}, nil
}
