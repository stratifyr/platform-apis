package client

import (
	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/portfolio/services"
	"github.com/stratifyr/platform-apis/internal/domains/portfolio/stores"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type PortfolioClient interface {
	CreatePlayPortfolio(ctx *gofr.Context, userID int) error
}

type portfolioClient struct {
	portfolio services.PortfolioService
}

func NewPortfolioClient() *portfolioClient {
	securityClient := client.NewSecurityClient()

	universeSecurityStore := stores.NewUniverseSecurityStore()
	universeStore := stores.NewUniverseStore(universeSecurityStore)
	strategyStore := stores.NewStrategyStore(stores.NewStrategyMetricStore())
	portfolioStore := stores.NewPortfolioStore()

	universeService := services.NewUniverseService(securityClient, portfolioStore, strategyStore, universeStore)
	strategyService := services.NewStrategyService(securityClient, portfolioStore, strategyStore)
	portfolioService := services.NewPortfolioService(securityClient, universeService,
		strategyService, universeSecurityStore, portfolioStore)

	return &portfolioClient{portfolio: portfolioService}
}

func (c *portfolioClient) CreatePlayPortfolio(ctx *gofr.Context, userID int) error {
	_, err := c.portfolio.Create(ctx, &services.PortfolioCreate{
		UserID:            userID,
		Name:              "Play Portfolio",
		RebalanceInterval: 5,
		NoOfHoldings:      10,
		CashBalance:       500000,
		PopulateHoldings:  true,
	})
	if err != nil {
		ctx.Logger.Errorf("failed to create play portfolio for user %d: %v", userID, err)

		return err
	}

	return nil
}
