//nolint:err113 // job errors include the remote market data response details.
package daemon

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/service"

	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type securitySharesLoader struct {
	securityClient client.SecurityClient
}

func NewSecuritySharesLoader(securityClient client.SecurityClient) Processor {
	return &securitySharesLoader{securityClient: securityClient}
}

func (l *securitySharesLoader) Do(ctx *gofr.Context) (logs *services.Logs, err error) {
	logs = initializeJobLogs("load_security_shares")
	defer func() { recordJobCompletionLogs(logs, err) }()

	securities, err := l.securityClient.GetSecurities(ctx)
	if err != nil {
		return logs, err
	}

	var symbols = make([]string, len(securities))

	for i := range securities {
		symbols[i] = securities[i].Symbol
	}

	freeFloatSharesMap, err := l.getFreeFloatShares(ctx, symbols)
	if err != nil {
		return logs, err
	}

	for i := range symbols {
		freeFloatShares, ok := freeFloatSharesMap[symbols[i]]
		if !ok {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s pre open data not found", symbols[i]))
			continue
		}

		payload := &client.SecurityUpsert{
			Symbol:          symbols[i],
			FreeFloatShares: freeFloatShares,
		}

		if err = l.securityClient.UpsertSecurity(ctx, payload); err != nil {
			logs.Errors = append(logs.Errors, fmt.Sprint(symbols[i], err))
			continue
		}

		logs.Success = append(logs.Success, fmt.Sprintf("%s {shares=%d}", symbols[i], freeFloatShares))
		ctx.Logger.Info(logs.Success[len(logs.Success)-1])
	}

	return logs, nil
}

func (*securitySharesLoader) getFreeFloatShares(ctx *gofr.Context, symbols []string) (map[string]int, error) {
	var targetSymbols = make(map[string]struct{})
	for _, symbol := range symbols {
		targetSymbols[symbol] = struct{}{}
	}

	httpService := service.NewHTTPService("https://www.nseindia.com", ctx.Logger, nil)
	apiName := "api/NextApi/apiClient/cmPreOpenApi"
	queryParams := map[string]any{"functionName": "getPreOpenData", "category": "ALL", "symbol": ""}

	resp, err := httpService.GetWithHeaders(ctx, apiName, queryParams, map[string]string{HeaderUserAgent: BrowserUserAgent})
	if err != nil {
		return nil, fmt.Errorf("failed GET /%s, err: %w", apiName, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("non 200 resp GET /%s, resp: %s", apiName, string(body))
	}

	var res struct {
		Data []*struct {
			Symbol      string  `json:"symbol"`
			PrevClose   float64 `json:"prevClose"`
			FFMarketCap float64 `json:"ffmMarketCap"`
		} `json:"data"`
	}

	err = json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		return nil, fmt.Errorf("unexpected resp GET /%s, err: %w", apiName, err)
	}

	var freeFloatShares = make(map[string]int)

	for i := range res.Data {
		symbol := res.Data[i].Symbol
		if _, ok := targetSymbols[symbol]; ok {
			freeFloatShares[symbol] = int(res.Data[i].FFMarketCap / res.Data[i].PrevClose)
		}
	}

	return freeFloatShares, nil
}
