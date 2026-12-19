package services

import (
	"encoding/json"
	"slices"
	"time"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/data/stores"
)

const (
	StatusCreated   = "CREATED"
	StatusCompleted = "COMPLETED"
	StatusFailed    = "FAILED"
)

type JobService interface {
	List(ctx *gofr.Context, f *JobFilter, page, perPage int) ([]*Job, int, error)
	Create(ctx *gofr.Context, payload *JobCreate) (*Job, error)
	Patch(ctx *gofr.Context, id int, payload *JobUpdate) (*Job, error)
	Delete(ctx *gofr.Context, id int) error
}

type Logs struct {
	Job     string            `json:"job"`
	Meta    map[string]string `json:"meta"`
	Success []string          `json:"success"`
	Errors  []string          `json:"errors"`
}

type JobFilter struct {
	Status string
}

type Job struct {
	ID        int
	Type      stores.JobType
	Status    string
	Logs      *Logs
	CreatedAt time.Time
	UpdatedAt time.Time
}

type JobCreate struct {
	Type string
}

type JobUpdate struct {
	Status string
	Logs   *Logs
}

type jobService struct {
	store stores.JobStore
}

func NewJobService(store stores.JobStore) *jobService {
	return &jobService{store: store}
}

func (s *jobService) List(ctx *gofr.Context, f *JobFilter, page, perPage int) ([]*Job, int, error) {
	limit := perPage
	offset := limit * (page - 1)

	filter := &stores.JobFilter{
		Status: f.Status,
	}

	models, err := s.store.List(ctx, filter, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	slices.SortFunc(models, func(a, b *stores.Job) int {
		if a.CreatedAt.After(b.CreatedAt) {
			return -1
		}

		return 1
	})

	count, err := s.store.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	if count == 0 {
		return nil, 0, nil
	}

	var resp = make([]*Job, len(models))

	for i := range models {
		resp[i], err = s.buildResp(models[i])
		if err != nil {
			return nil, 0, err
		}
	}

	return resp, count, nil
}

func (s *jobService) Create(ctx *gofr.Context, payload *JobCreate) (*Job, error) {
	jobType, err := stores.JobTypeFromString(payload.Type)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	model := &stores.Job{
		Type:      jobType,
		Status:    StatusCreated,
		Logs:      nil,
		CreatedAt: now,
		UpdatedAt: now,
	}

	job, err := s.store.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return s.buildResp(job)
}

func (s *jobService) Patch(ctx *gofr.Context, id int, payload *JobUpdate) (*Job, error) {
	job, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return nil, err
	}

	if payload.Status != "" && payload.Status != job.Status {
		if job.Status != StatusCreated || (payload.Status != StatusCompleted && payload.Status != StatusFailed) {
			return nil, ErrInvalidStatusChange
		}

		job.Status = payload.Status
	}

	if payload.Logs != nil {
		rawLogs, err := json.Marshal(payload.Logs)
		if err != nil {
			return nil, err
		}

		msg := json.RawMessage(rawLogs)
		job.Logs = &msg
	}

	job.UpdatedAt = time.Now()

	job, err = s.store.Update(ctx, id, job)
	if err != nil {
		return nil, err
	}

	return s.buildResp(job)
}

func (s *jobService) Delete(ctx *gofr.Context, id int) error {
	_, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return err
	}

	err = s.store.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (*jobService) buildResp(model *stores.Job) (*Job, error) {
	var logs *Logs

	if model.Logs != nil {
		logs = new(Logs)
		if err := json.Unmarshal(*model.Logs, logs); err != nil {
			return nil, err
		}
	}

	resp := &Job{
		ID:        model.ID,
		Type:      model.Type,
		Status:    model.Status,
		Logs:      logs,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}

	return resp, nil
}
