//nolint:err113 // job errors include the remote market data response details.
package daemon

import (
	"fmt"
	"time"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/data/providers"
	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type usSecurityStatsLoader struct {
	dataProvider   providers.USProvider
	securityClient client.SecurityClient
}

func NewUsSecurityStatsLoader(dataProvider providers.USProvider, securityClient client.SecurityClient) Processor {
	return &usSecurityStatsLoader{dataProvider, securityClient}
}

//nolint:gocyclo // job implementations mirror sequential market data loading steps
func (s *usSecurityStatsLoader) Do(ctx *gofr.Context) (logs *services.Logs, err error) {
	logs = initializeJobLogs("load_us_security_stats")
	defer func() { recordJobCompletionLogs(logs, err) }()

	today := time.Now().AddDate(0, 0, -1)

	marketDays, err := s.securityClient.GetMarketDays(ctx, ExchangeNASDAQ, today, today)
	if err != nil {
		return logs, err
	}

	if len(marketDays) != 1 || marketDays[0].Format(time.DateOnly) != today.Format(time.DateOnly) {
		return logs, fmt.Errorf("cannot load stats on market holiday %v", today.Format(time.DateOnly))
	}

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

	ohlcvData, err := s.dataProvider.EquityOHLCV(ctx, symbols)
	if err != nil {
		return logs, err
	}

	for i := range symbols {
		ohlcv, ok := ohlcvData[symbols[i]]
		if !ok {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s ohlcv data not found", symbols[i]))
			continue
		}

		payload := &client.SecurityStatUpsert{
			SecurityID: securityIDMap[symbols[i]],
			Date:       today,
			Open:       ohlcv.Open,
			Close:      ohlcv.Close,
			High:       ohlcv.High,
			Low:        ohlcv.Low,
			Volume:     ohlcv.Volume,
		}

		if err = s.securityClient.UpsertSecurityStat(ctx, payload); err != nil {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s %v", symbols[i], err))
			continue
		}

		// to warm the cache for backtests
		if _, err = s.securityClient.GetHistoricalData(ctx, securityIDMap[symbols[i]]); err != nil {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s %v", symbols[i], err))
			continue
		}

		logs.Success = append(logs.Success, fmt.Sprintf("%s %s", symbols[i], ohlcv))
		ctx.Logger.Info(logs.Success[len(logs.Success)-1])
	}

	return logs, nil
}
