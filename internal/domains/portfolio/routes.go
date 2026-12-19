package portfolio

import (
	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/portfolio/handlers"
	"github.com/stratifyr/platform-apis/internal/domains/portfolio/services"
	"github.com/stratifyr/platform-apis/internal/domains/portfolio/stores"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

func Register(app *gofr.App) {
	securityClient := client.NewSecurityClient()

	universeSecurityStore := stores.NewUniverseSecurityStore()
	universeStore := stores.NewUniverseStore(universeSecurityStore)
	strategyMetricStore := stores.NewStrategyMetricStore()
	strategyStore := stores.NewStrategyStore(strategyMetricStore)
	portfolioStore := stores.NewPortfolioStore()

	universeService := services.NewUniverseService(securityClient, portfolioStore, strategyStore, universeStore)
	universeSecurityService := services.NewUniverseSecurityService(universeService, portfolioStore,
		universeStore, universeSecurityStore)
	strategyService := services.NewStrategyService(securityClient, portfolioStore, strategyStore)
	portfolioService := services.NewPortfolioService(securityClient, universeService,
		strategyService, universeSecurityStore, portfolioStore)
	backTestService := services.NewBackTestService(securityClient, portfolioService)

	universeHandler := handlers.NewUniverseHandler(universeService)
	universeSecurityHandler := handlers.NewUniverseSecurityHandler(universeSecurityService)
	strategyHandler := handlers.NewStrategyHandler(strategyService)
	portfolioHandler := handlers.NewPortfolioHandler(portfolioService)
	backTestHandler := handlers.NewBackTestHandler(backTestService)

	app.GET("/portfolios", portfolioHandler.List)
	app.POST("/portfolios", portfolioHandler.Create)
	app.GET("/portfolios/{id}", portfolioHandler.GetByID)
	app.PATCH("/portfolios/{id}", portfolioHandler.Patch)
	app.DELETE("/portfolios/{id}", portfolioHandler.Delete)

	app.GET("/portfolios/{id}/strategy", strategyHandler.GetByPortfolioID)
	app.PATCH("/strategies/{id}", strategyHandler.Patch)

	app.GET("/portfolios/{id}/universe", universeHandler.GetByPortfolioID)
	app.PATCH("/universes/{id}", universeHandler.Patch)

	app.POST("/universe-securities", universeSecurityHandler.Create)
	app.PATCH("/universe-securities/{id}", universeSecurityHandler.Patch)
	app.DELETE("/universe-securities/{id}", universeSecurityHandler.Delete)

	app.POST("/back-tests", backTestHandler.Create)
	app.POST("/back-tests/pdf", backTestHandler.Download)
}
