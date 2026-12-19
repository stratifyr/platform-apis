package services

import (
	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/data/stores"
)

type JobTypeService interface {
	List(ctx *gofr.Context) []stores.JobType
}

type jobTypeService struct {
	store stores.JobTypeStore
}

func NewJobTypeService(store stores.JobTypeStore) *jobTypeService {
	return &jobTypeService{store: store}
}

func (s *jobTypeService) List(ctx *gofr.Context) []stores.JobType {
	return s.store.List(ctx)
}
