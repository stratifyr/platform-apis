package services

var (
	ErrMarketDayNotFound = &Error{500, "market day not found"}
	ErrDateRangeTooLong  = &Error{400, "date range is too long"}
	ErrMarketHolidayStat = &Error{400, "cannot add stat for market holiday"}
	ErrInvalidDateRange  = &Error{400, "invalid date range"}
	ErrInvalidExchange   = &Error{400, "invalid exchange or exchangeId"}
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
