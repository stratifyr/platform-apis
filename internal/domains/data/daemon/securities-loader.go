//nolint:err113 // job errors include the remote market data response details.
package daemon

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/service"

	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type securitiesLoader struct {
	securityClient client.SecurityClient
}

func NewSecuritiesLoader(securityClient client.SecurityClient) Processor {
	return &securitiesLoader{
		securityClient: securityClient,
	}
}

func (l *securitiesLoader) Do(ctx *gofr.Context) (logs *services.Logs, err error) {
	logs = initializeJobLogs("load_securities")
	defer func() { recordJobCompletionLogs(logs, err) }()

	securities, err := l.getNifty500Securities(ctx)
	if err != nil {
		return logs, err
	}

	for _, payload := range securities {
		if err := l.securityClient.UpsertSecurity(ctx, payload); err != nil {
			return logs, err
		}

		logs.Success = append(logs.Success, fmt.Sprintf("%s {isin=%s, industry=%s, name=%s}",
			payload.Symbol, payload.ISIN, payload.Industry, payload.Name))
		ctx.Logger.Info(logs.Success[len(logs.Success)-1])
	}

	return logs, nil
}

//nolint:gocyclo // CSV parsing requires multiple validation branches
func (*securitiesLoader) getNifty500Securities(ctx *gofr.Context) ([]*client.SecurityUpsert, error) {
	httpService := service.NewHTTPService("https://www.niftyindices.com", ctx.Logger, nil)
	fileName := "ind_nifty500list.csv"
	apiName := fmt.Sprintf("IndexConstituent/%s", fileName)

	resp, err := httpService.GetWithHeaders(ctx, apiName, nil, map[string]string{HeaderUserAgent: BrowserUserAgent})
	if err != nil {
		return nil, fmt.Errorf("failed GET /%s, err: %w", apiName, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("non 200 resp GET /%s, resp: %s", apiName, string(body))
	}

	reader := csv.NewReader(resp.Body)
	reader.FieldsPerRecord = -1

	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read %s headers, err: %w", fileName, err)
	}

	idx := func(col string) (int, error) {
		i := slices.Index(headers, col)
		if i < 0 {
			return -1, fmt.Errorf("missing column %q in %s", col, fileName)
		}

		return i, nil
	}

	idxISIN, err := idx("ISIN Code")
	if err != nil {
		return nil, err
	}

	idxSymbol, err := idx("Symbol")
	if err != nil {
		return nil, err
	}

	idxIndustry, err := idx("Industry")
	if err != nil {
		return nil, err
	}

	idxName, err := idx("Company Name")
	if err != nil {
		return nil, err
	}

	var (
		securities []*client.SecurityUpsert
		rowNo      = 1
	)

	for {
		row, rowErr := reader.Read()
		if rowErr == io.EOF {
			break
		}

		if rowErr != nil {
			return nil, fmt.Errorf("failed to read %s row %d, err: %w", fileName, rowNo, rowErr)
		}

		rowNo++

		security := &client.SecurityUpsert{
			Exchange: ExchangeNSE,
			ISIN:     strings.TrimSpace(row[idxISIN]),
			Symbol:   strings.TrimSpace(row[idxSymbol]),
			Industry: strings.TrimSpace(row[idxIndustry]),
			Name:     strings.TrimSpace(row[idxName]),
		}

		if strings.Contains(security.Symbol, "DUMMY") {
			ctx.Logger.Warnf("skipping %s in %s", security.Symbol, fileName)
			continue
		}

		securities = append(securities, security)
	}

	return securities, nil
}
