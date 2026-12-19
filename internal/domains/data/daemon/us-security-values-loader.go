package daemon

import (
	"fmt"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/data/providers"
	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type usSecurityValuesLoader struct {
	dataProvider   providers.USProvider
	securityClient client.SecurityClient
}

func NewUsSecurityValuesLoader(dataProvider providers.USProvider, securityClient client.SecurityClient) Processor {
	return &usSecurityValuesLoader{dataProvider: dataProvider, securityClient: securityClient}
}

func (l *usSecurityValuesLoader) Do(ctx *gofr.Context) (logs *services.Logs, err error) {
	logs = initializeJobLogs("load_us_security_values")
	defer func() { recordJobCompletionLogs(logs, err) }()

	securities, err := l.securityClient.GetSecurities(ctx)
	if err != nil {
		return logs, err
	}

	var symbols = make([]string, 0, len(securities))

	for i := range securities {
		if securities[i].Exchange == ExchangeNASDAQ {
			symbols = append(symbols, securities[i].Symbol)
		}
	}

	ltpValues, err := l.dataProvider.EquityLTP(ctx, symbols)
	if err != nil {
		return logs, err
	}

	for i := range symbols {
		ltp, ok := ltpValues[symbols[i]]
		if !ok {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s ltp data not found", symbols[i]))
			continue
		}

		payload := &client.SecurityUpsert{
			Symbol: symbols[i],
			LTP:    ltp,
			Volume: 0,
		}

		if err = l.securityClient.UpsertSecurity(ctx, payload); err != nil {
			logs.Errors = append(logs.Errors, fmt.Sprint(symbols[i], err))
			continue
		}

		logs.Success = append(logs.Success, fmt.Sprintf("%s {ltp=%0.2f, vol=%d}", symbols[i], payload.LTP, payload.Volume))
		ctx.Logger.Info(logs.Success[len(logs.Success)-1])
	}

	var exchangeRate float64

	exchangeRate, err = l.dataProvider.ExchangeRate(ctx)
	if err != nil {
		logs.Errors = append(logs.Errors, fmt.Sprint("failed to get exchange rate", err))
	}

	if err = l.securityClient.UpsertExchange(ctx, &client.ExchangeUpsert{
		Name:      ExchangeNASDAQ,
		ForexRate: exchangeRate,
	}); err != nil {
		logs.Errors = append(logs.Errors, fmt.Sprint("failed to get forex rate", err))
	}

	logs.Success = append(logs.Success, fmt.Sprintf("USD/INR {exchange_rate=%0.2f}", exchangeRate))
	ctx.Logger.Info(logs.Success[len(logs.Success)-1])

	return logs, nil
}
