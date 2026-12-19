package daemon

import (
	"errors"
	"fmt"
	"time"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/data/providers"
	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/data/stores"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

const (
	pollInterval = 30 * time.Second
)

type Processor interface {
	Do(ctx *gofr.Context) (*services.Logs, error)
}

type Daemon struct {
	jobService     services.JobService
	dataProvider   providers.Provider
	usDataProvider providers.USProvider
	securityClient client.SecurityClient
}

func New(jobService services.JobService, dataProvider providers.Provider,
	usDataProvider providers.USProvider, securityClient client.SecurityClient) *Daemon {
	return &Daemon{
		jobService:     jobService,
		dataProvider:   dataProvider,
		usDataProvider: usDataProvider,
		securityClient: securityClient,
	}
}

func (d *Daemon) Start(ctx *gofr.Context) error {
	go func() {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				ctx.Logger.Debug("looking for pending jobs...")

				if err := d.processJob(ctx); err != nil {
					ctx.Logger.Warnf("failed to process data job: %v", err)
				}
			case <-ctx.Done():
				ctx.Logger.Info("shutting down data job daemon...")
				return
			}
		}
	}()

	return nil
}

func (d *Daemon) processJob(ctx *gofr.Context) error {
	pendingJobs, _, err := d.jobService.List(ctx, &services.JobFilter{Status: services.StatusCreated}, 1, 1)
	if err != nil {
		return err
	}

	if len(pendingJobs) < 1 {
		ctx.Logger.Debug("no pending job found")
		return nil
	}

	pendingJob := pendingJobs[0]

	ctx.Logger.Infof("processing %s job id:%d", pendingJob.Type, pendingJob.ID)

	logs, err := d.process(ctx, pendingJob.Type)
	if err != nil {
		d.updateJobStatus(ctx, pendingJob.ID, services.StatusFailed, logs)

		return err
	}

	d.updateJobStatus(ctx, pendingJob.ID, services.StatusCompleted, logs)

	ctx.Logger.Infof("processed %s job id:%d", pendingJob.Type, pendingJob.ID)

	return nil
}

var ErrInvalidJobType = errors.New("invalid market data job type")

//nolint:gocyclo // job type dispatch requires one case per job type
func (d *Daemon) process(ctx *gofr.Context, jobType stores.JobType) (*services.Logs, error) {
	switch jobType {
	case stores.LoadSecurities:
		return NewSecuritiesLoader(d.securityClient).Do(ctx)
	case stores.LoadSecurityValues:
		return NewSecurityValuesLoader(d.dataProvider, d.securityClient).Do(ctx)
	case stores.LoadSecurityStats:
		return NewSecurityStatsLoader(d.dataProvider, d.securityClient).Do(ctx)
	case stores.LoadSecurityShares:
		return NewSecuritySharesLoader(d.securityClient).Do(ctx)
	case stores.BackfillSecurityStats:
		return NewSecurityStatsBackfiller(d.dataProvider, d.securityClient).Do(ctx)
	case stores.LoadIndices:
		return NewIndicesLoader(d.securityClient).Do(ctx)
	case stores.LoadIndexValues:
		return NewIndexValuesLoader(d.dataProvider, d.securityClient).Do(ctx)
	case stores.LoadIndexStats:
		return NewIndexStatsLoader(d.dataProvider, d.securityClient).Do(ctx)
	case stores.BackfillIndexStats:
		return NewIndexStatsBackfiller(d.dataProvider, d.securityClient).Do(ctx)
	case stores.LoadUsSecurities:
		return NewUSSecuritiesLoader(d.securityClient).Do(ctx)
	case stores.LoadUsSecurityValues:
		return NewUsSecurityValuesLoader(d.usDataProvider, d.securityClient).Do(ctx)
	case stores.LoadUsSecurityStats:
		return NewUsSecurityStatsLoader(d.usDataProvider, d.securityClient).Do(ctx)
	case stores.BackfillUsSecurityStats:
		return NewUsSecurityStatsBackfiller(d.usDataProvider, d.securityClient).Do(ctx)
	case stores.LoadUsIndices:
		return NewUsIndicesLoader(d.securityClient).Do(ctx)
	case stores.LoadUsIndexValues:
		return NewUsIndexValuesLoader(d.usDataProvider, d.securityClient).Do(ctx)
	case stores.LoadUsIndexStats:
		return NewUsIndexStatsLoader(d.usDataProvider, d.securityClient).Do(ctx)
	case stores.BackfillUsIndexStats:
		return NewUsIndexStatsBackfiller(d.usDataProvider, d.securityClient).Do(ctx)
	default:
		return nil, fmt.Errorf("%w: %d", ErrInvalidJobType, jobType)
	}
}

func (d *Daemon) updateJobStatus(ctx *gofr.Context, id int, status string, logs *services.Logs) {
	if _, err := d.jobService.Patch(ctx, id, &services.JobUpdate{Status: status, Logs: logs}); err != nil {
		ctx.Logger.Warnf("failed to update job %d status to %s: %v", id, status, err)
	}
}

func initializeJobLogs(jobName string) *services.Logs {
	return &services.Logs{
		Job: jobName,
		Meta: map[string]string{
			"start_time": time.Now().Format(time.DateTime),
		},
	}
}

func recordJobCompletionLogs(logs *services.Logs, err error) {
	if err != nil {
		logs.Errors = append(logs.Errors, err.Error())
	}

	logs.Meta["end_time"] = time.Now().Format(time.DateTime)
}
