//nolint:dupl // paired NSE and US backfillers share the same processing flow.
package daemon

import (
	"fmt"
	"slices"
	"time"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/data/providers"
	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type usSecurityStatsBackfiller struct {
	dataProvider   providers.USProvider
	securityClient client.SecurityClient
}

func NewUsSecurityStatsBackfiller(dataProvider providers.USProvider, securityClient client.SecurityClient) Processor {
	return &usSecurityStatsBackfiller{dataProvider: dataProvider, securityClient: securityClient}
}

//nolint:gocyclo // job implementations mirror sequential market data loading steps
func (s *usSecurityStatsBackfiller) Do(ctx *gofr.Context) (logs *services.Logs, err error) {
	logs = initializeJobLogs("backfill_us_security_stats")
	defer func() { recordJobCompletionLogs(logs, err) }()

	today := time.Now()
	fourYearsEarlier := today.AddDate(-4, 0, 0)
	startDate, endDate := fourYearsEarlier, today.AddDate(0, 0, -1)
	logs.Meta["backfill_period"] = fmt.Sprintf("%s - %s", startDate.Format(time.DateOnly), endDate.Format(time.DateOnly))

	securities, err := s.securityClient.GetSecurities(ctx)
	if err != nil {
		return logs, err
	}

	var (
		symbols       = make([]string, 0, len(securities))
		securityIDMap = make(map[string]int)
	)

	for i := range securities {
		if securities[i].Exchange == ExchangeNASDAQ {
			symbols = append(symbols, securities[i].Symbol)
			securityIDMap[securities[i].Symbol] = securities[i].ID
		}
	}

	marketDays, err := s.securityClient.GetMarketDays(ctx, ExchangeNASDAQ, startDate, endDate)
	if err != nil {
		return logs, err
	}

	for i := range symbols {
		historicalData, err := s.dataProvider.EquityHistoricalOHLCV(ctx, symbols[i], startDate, endDate)
		if err != nil {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s %v", symbols[i], err))
			continue
		}

		slices.SortFunc(marketDays, func(a, b time.Time) int {
			if a.After(b) {
				return -1
			}

			return 1
		})

		for j, date := range marketDays {
			if j == len(marketDays)-1 {
				logs.Success = append(logs.Success, fmt.Sprintf("%s {start=%s end=%s}",
					symbols[i], marketDays[0].Format(time.DateOnly), date.Format(time.DateOnly)))

				ctx.Logger.Info(logs.Success[len(logs.Success)-1])
			}

			idx := slices.IndexFunc(historicalData, func(ohlc *providers.HistoricalOHLCV) bool {
				return ohlc.Date.Format(time.DateOnly) == date.Format(time.DateOnly)
			})

			if idx == -1 {
				if j != len(marketDays)-1 {
					logs.Success = append(logs.Success, fmt.Sprintf("%s {start=%s end=%s}",
						symbols[i], marketDays[0].Format(time.DateOnly), date.Format(time.DateOnly)))
				}

				ctx.Logger.Info(logs.Success[len(logs.Success)-1])

				break
			}

			payload := &client.SecurityStatUpsert{
				SecurityID: securityIDMap[symbols[i]],
				Date:       date,
				Open:       historicalData[idx].Open,
				Close:      historicalData[idx].Close,
				High:       historicalData[idx].High,
				Low:        historicalData[idx].Low,
				Volume:     historicalData[idx].Volume,
			}

			if err = s.securityClient.UpsertSecurityStat(ctx, payload); err != nil {
				logs.Errors = append(logs.Errors, fmt.Sprintf("%s %s %v", symbols[i], date.Format(time.DateOnly), err))
				continue
			}
		}

		// to warm the cache for backtests
		if _, err = s.securityClient.GetHistoricalData(ctx, securityIDMap[symbols[i]]); err != nil {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s %v", symbols[i], err))
			continue
		}
	}

	return logs, nil
}
