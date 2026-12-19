package data

import (
	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/data/daemon"
	"github.com/stratifyr/platform-apis/internal/domains/data/handlers"
	"github.com/stratifyr/platform-apis/internal/domains/data/providers"
	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/data/stores"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

func Register(app *gofr.App) {
	jobTypeStore := stores.NewJobTypeStore()
	jobStore := stores.NewJobStore()

	jobTypeService := services.NewJobTypeService(jobTypeStore)
	jobService := services.NewJobService(jobStore)

	jobTypeHandler := handlers.NewJobTypeHandler(jobTypeService)
	jobHandler := handlers.NewJobHandler(jobService)

	dataProvider, err := providers.New(app)
	if err != nil {
		app.Logger().Fatalf("failed to get data provider, err: %v", err)
	}

	usDataProvider, err := providers.NewUS(app)
	if err != nil {
		app.Logger().Fatalf("failed to get US data provider, err: %v", err)
	}

	securityClient := client.NewSecurityClient()
	jobDaemon := daemon.New(jobService, dataProvider, usDataProvider, securityClient)

	app.GET("/job-types", jobTypeHandler.List)

	app.GET("/jobs", jobHandler.List)
	app.POST("/jobs", jobHandler.Create)
	app.PATCH("/jobs/{id}", jobHandler.Patch)
	app.DELETE("/jobs/{id}", jobHandler.Delete)

	app.OnStart(jobDaemon.Start)
}
