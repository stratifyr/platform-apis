package security

import (
	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/security/handlers"
	"github.com/stratifyr/platform-apis/internal/domains/security/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/stores"
)

func Register(app *gofr.App) {
	metricStore := stores.NewMetricStore()
	exchangeStore := stores.NewExchangeStore()
	securityStore := stores.NewSecurityStore()
	marketHolidayStore := stores.NewMarketHolidayStore()
	securityStatStore := stores.NewSecurityStatStore()
	securityMetricStore := stores.NewSecurityMetricStore()
	indexConstituentStore := stores.NewIndexConstituentStore()
	indexStatStore := stores.NewIndexStatStore()
	indexStore := stores.NewIndexStore(indexConstituentStore)

	metricService := services.NewMetricService(metricStore)
	exchangeService := services.NewExchangeService(exchangeStore)
	marketHolidayService := services.NewMarketHolidayService(exchangeService, marketHolidayStore)
	marketDayService := services.NewMarketDayService(exchangeService, marketHolidayStore)
	securityMetricService := services.NewSecurityMetricService(marketDayService, metricService,
		securityStatStore, securityMetricStore, securityStore)
	securityService := services.NewSecurityService(marketDayService, securityMetricService,
		exchangeService, securityStatStore, securityStore)
	indexService := services.NewIndexService(marketDayService, securityService,
		exchangeService, indexStatStore, indexStore)

	metricHandler := handlers.NewMetricHandler(metricService)
	marketHolidayHandler := handlers.NewMarketHolidayHandler(marketHolidayService)
	securityHandler := handlers.NewSecurityHandler(securityService)
	indexHandler := handlers.NewIndexHandler(indexService)

	app.GET("/securities", securityHandler.List)
	app.GET("/securities/{id}/historical-data", securityHandler.GetHistoricalData)

	app.GET("/indices", indexHandler.List)
	app.GET("/metrics", metricHandler.List)

	app.GET("/market-holidays", marketHolidayHandler.List)
	app.POST("/market-holidays", marketHolidayHandler.Create)
	app.PATCH("/market-holidays/{id}", marketHolidayHandler.Patch)
	app.DELETE("/market-holidays/{id}", marketHolidayHandler.Delete)
}
