package services

var (
	ErrNotEnoughMetricsForStrategy = &Error{500, "not enough metrics to build random strategy"}
	ErrUnavailableIndices          = &Error{500, "indices unavailable"}
	ErrPortfolioUniverseNotFound   = &Error{500, "portfolio missing associated universe"}
	ErrPortfolioStrategyNotFound   = &Error{500, "portfolio missing associated strategy"}
	ErrStrategyMetricNotFound      = &Error{500, "metric not found"}
	ErrForbidden                   = &Error{403, "forbidden"}
	ErrNotEnoughFunds              = &Error{400, "not enough funds to withdraw"}
	ErrNotEnoughCashToBuyUnits     = &Error{400, "not enough cash to buy units"}
	ErrWeightsSumNot100            = &Error{400, "sum of weights must equal 100"}
	ErrMaxPortfoliosReached        = &Error{400, "maximum of 10 portfolios allowed per user"}
	ErrExitHoldingsFirst           = &Error{400, "please exit all holdings to remove from portfolio"}
	ErrSellExceedsHolding          = &Error{400, "sell quantity exceeds holding"}
	ErrNotEnoughSecurities         = &Error{400, "not enough securities in chosen universe"}
	ErrIndexNotFound               = &Error{400, "index not found"}
	ErrNoMarketDaysInRange         = &Error{400, "no market days in requested backtest range"}
	ErrNoPriorMarketDay            = &Error{400, "no prior market day available to rank initial holdings"}
	ErrBackTestRangeTooLong        = &Error{400, "backtest range must not exceed 3 years"}
)

type Error struct {
	httpCode int
	message  string
}

func (e *Error) Error() string {
	return e.message
}

func (e *Error) StatusCode() int {
	return e.httpCode
}
