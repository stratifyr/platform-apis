package daemon

import (
	"fmt"
	"time"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/data/providers"
	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type securityValuesLoader struct {
	dataProvider   providers.Provider
	securityClient client.SecurityClient
}

func NewSecurityValuesLoader(dataProvider providers.Provider, securityClient client.SecurityClient) Processor {
	return &securityValuesLoader{dataProvider: dataProvider, securityClient: securityClient}
}

func (l *securityValuesLoader) Do(ctx *gofr.Context) (logs *services.Logs, err error) {
	logs = initializeJobLogs("load_security_values")
	defer func() { recordJobCompletionLogs(logs, err) }()

	securities, err := l.securityClient.GetSecurities(ctx)
	if err != nil {
		return logs, err
	}

	var symbols = make([]string, 0, len(securities))

	for i := range securities {
		if securities[i].Exchange == ExchangeNSE {
			symbols = append(symbols, securities[i].Symbol)
		}
	}

	ltpValues, err := l.dataProvider.EquityLTP(ctx, symbols)
	if err != nil {
		return logs, err
	}

	time.Sleep(1 * time.Second)

	ohlcvValues, err := l.dataProvider.EquityOHLCV(ctx, symbols)
	if err != nil {
		return logs, err
	}

	for i := range symbols {
		ltp, ok := ltpValues[symbols[i]]
		if !ok {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s ltp data not found", symbols[i]))
			continue
		}

		ohlcv, ok := ohlcvValues[symbols[i]]
		if !ok {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s volume data not found", symbols[i]))
			continue
		}

		payload := &client.SecurityUpsert{
			Symbol: symbols[i],
			LTP:    ltp,
			Volume: ohlcv.Volume,
		}

		if err = l.securityClient.UpsertSecurity(ctx, payload); err != nil {
			logs.Errors = append(logs.Errors, fmt.Sprint(symbols[i], err))
			continue
		}

		logs.Success = append(logs.Success, fmt.Sprintf("%s {ltp=%0.2f, vol=%d}", symbols[i], payload.LTP, payload.Volume))
		ctx.Logger.Info(logs.Success[len(logs.Success)-1])
	}

	return logs, nil
}
