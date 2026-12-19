//nolint:err113 // job errors include the remote market data response details.
package daemon

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/service"

	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type usIndicesLoader struct {
	securityClient client.SecurityClient
}

func NewUsIndicesLoader(securityClient client.SecurityClient) Processor {
	return &usIndicesLoader{
		securityClient: securityClient,
	}
}

func (l *usIndicesLoader) Do(ctx *gofr.Context) (logs *services.Logs, err error) {
	logs = initializeJobLogs("load_us_indices")
	defer func() { recordJobCompletionLogs(logs, err) }()

	securities, err := l.securityClient.GetSecurities(ctx)
	if err != nil {
		return logs, err
	}

	var securityIDBySymbol = make(map[string]int)

	for i := range securities {
		securityIDBySymbol[securities[i].Symbol] = securities[i].ID
	}

	var symbols []string

	symbols, err = l.getNasdaq100Constituents(ctx)
	if err != nil {
		return logs, err
	}

	var securityIDs []int

	for _, symbol := range symbols {
		securityID, ok := securityIDBySymbol[symbol]
		if !ok {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s %s security id not found", "NASDAQ 100", symbol))
			continue
		}

		securityIDs = append(securityIDs, securityID)
	}

	payload := &client.IndexUpsert{
		Exchange:    ExchangeNASDAQ,
		Name:        "NASDAQ 100",
		SecurityIDs: securityIDs,
	}

	if err := l.securityClient.UpsertIndex(ctx, payload); err != nil {
		return logs, err
	}

	logs.Success = append(logs.Success, fmt.Sprintf("%s {count=%d, symbols=%s}", "NASDAQ 100", len(symbols), strings.Join(symbols, ",")))
	ctx.Logger.Info(logs.Success[len(logs.Success)-1])

	return logs, nil
}

func (*usIndicesLoader) getNasdaq100Constituents(ctx *gofr.Context) ([]string, error) {
	httpService := service.NewHTTPService("https://api.nasdaq.com", ctx.Logger, nil)
	apiName := "api/quote/list-type/nasdaq100"

	headers := map[string]string{
		HeaderUserAgent: BrowserUserAgent,
		"Accept":        "application/json, text/plain, */*",
	}

	resp, err := httpService.GetWithHeaders(ctx, apiName, nil, headers)
	if err != nil {
		return nil, fmt.Errorf("failed GET /%s, err: %w", apiName, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)

		return nil, fmt.Errorf("non 200 resp GET /%s, resp: %s", apiName, string(body))
	}

	var res struct {
		Data struct {
			Data struct {
				Rows []struct {
					Symbol        string `json:"symbol"`
					CompanyName   string `json:"companyName"`
					MarketCap     string `json:"marketCap"`
					LastSalePrice string `json:"lastSalePrice"`
				} `json:"rows"`
			} `json:"data"`
		} `json:"data"`
	}

	if err = json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("unexpected resp GET /%s, err: %w", apiName, err)
	}

	var symbols = make([]string, 0, len(res.Data.Data.Rows))

	for _, row := range res.Data.Data.Rows {
		symbols = append(symbols, row.Symbol)
	}

	return symbols, nil
}
