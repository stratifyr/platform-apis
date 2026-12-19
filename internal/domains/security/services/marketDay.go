package services

import (
	"slices"
	"time"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/http"

	"github.com/stratifyr/platform-apis/internal/domains/security/stores"
)

type MarketDayService interface {
	List(ctx *gofr.Context, f *MarketDayFilter) ([]time.Time, int, error)
	GetPreviousDay(ctx *gofr.Context, exchangeID int) (time.Time, error)
}

type MarketDayFilter struct {
	Exchange               string
	ExchangeID             int
	LastNDays              int
	LastNDaysFromReference *struct {
		N         int
		Reference time.Time
	}
	DateBetween *struct {
		StartDate time.Time
		EndDate   time.Time
	}
}

type marketDayService struct {
	exchangeService    ExchangeService
	marketHolidayStore stores.MarketHolidayStore
}

func NewMarketDayService(exchangeService ExchangeService, marketHolidayStore stores.MarketHolidayStore) *marketDayService {
	return &marketDayService{exchangeService: exchangeService, marketHolidayStore: marketHolidayStore}
}

//nolint:gocyclo // filter logic requires branching
func (s *marketDayService) List(ctx *gofr.Context, f *MarketDayFilter) ([]time.Time, int, error) {
	if f.Exchange == "" && f.ExchangeID == 0 {
		return nil, 0, ErrInvalidExchange
	}

	var (
		startDate time.Time
		endDate   time.Time
		n         int
	)

	switch {
	case f.LastNDays > 0:
		endDate = time.Now().UTC()
		n = f.LastNDays
	case f.LastNDaysFromReference != nil:
		endDate = f.LastNDaysFromReference.Reference
		n = f.LastNDaysFromReference.N
	case f.DateBetween != nil:
		startDate = f.DateBetween.StartDate
		endDate = f.DateBetween.EndDate
		n = int(endDate.Sub(startDate).Hours()/24) + 1 //nolint:mnd // hours in a day
	default:
		return nil, 0, http.ErrorMissingParam{Params: []string{"lastNDays", "dateBetween"}}
	}

	if n > 366*5 {
		return nil, 0, ErrDateRangeTooLong
	}

	if n < 1 {
		return nil, 0, ErrInvalidDateRange
	}

	if startDate.IsZero() {
		lookBackDays := max(n*2, 14) //nolint:mnd // lookback multiplier
		startDate = endDate.Add(-time.Duration(lookBackDays) * 24 * time.Hour)
	}

	exchangeID := f.ExchangeID

	if f.Exchange != "" {
		exchange, err := s.exchangeService.GetByName(ctx, f.Exchange)
		if err != nil {
			return nil, 0, err
		}

		exchangeID = exchange.ID
	}

	marketHolidays, err := s.marketHolidayStore.List(ctx, &stores.MarketHolidayFilter{
		ExchangeID: exchangeID,
		DateBetween: &struct {
			StartDate time.Time
			EndDate   time.Time
		}{StartDate: startDate, EndDate: endDate},
	}, 0, 0)
	if err != nil {
		return nil, 0, err
	}

	var marketDays []time.Time

	for date := endDate; len(marketDays) < n && date.Unix() >= startDate.Unix(); date = date.Add(-24 * time.Hour) {
		if date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
			continue
		}

		isHoliday := slices.ContainsFunc(marketHolidays, func(marketHoliday *stores.MarketHoliday) bool {
			return marketHoliday.Date.Format(time.DateOnly) == date.Format(time.DateOnly)
		})

		if isHoliday {
			continue
		}

		marketDays = append(marketDays, date)
	}

	return marketDays, len(marketDays), nil
}

func (s *marketDayService) GetPreviousDay(ctx *gofr.Context, exchangeID int) (time.Time, error) {
	dates, _, err := s.List(ctx, &MarketDayFilter{
		ExchangeID: exchangeID,
		LastNDaysFromReference: &struct {
			N         int
			Reference time.Time
		}{N: 2, Reference: time.Now()},
	})
	if err != nil {
		return time.Time{}, err
	}

	if len(dates) != 2 { //nolint:mnd // expected to return T-1
		return time.Time{}, ErrMarketDayNotFound
	}

	return dates[1], nil
}
