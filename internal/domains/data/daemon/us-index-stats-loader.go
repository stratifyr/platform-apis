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

type usIndexStatsLoader struct {
	dataProvider   providers.USProvider
	securityClient client.SecurityClient
}

func NewUsIndexStatsLoader(dataProvider providers.USProvider, securityClient client.SecurityClient) Processor {
	return &usIndexStatsLoader{dataProvider: dataProvider, securityClient: securityClient}
}

//nolint:gocyclo // job implementations mirror sequential market data loading steps
func (s *usIndexStatsLoader) Do(ctx *gofr.Context) (logs *services.Logs, err error) {
	logs = initializeJobLogs("load_us_index_stats")
	defer func() { recordJobCompletionLogs(logs, err) }()

	today := time.Now().AddDate(0, 0, -1)

	marketDays, err := s.securityClient.GetMarketDays(ctx, ExchangeNASDAQ, today, today)
	if err != nil {
		return logs, err
	}

	if len(marketDays) != 1 || marketDays[0].Format(time.DateOnly) != today.Format(time.DateOnly) {
		return logs, fmt.Errorf("cannot load stats on market holiday %v", today.Format(time.DateOnly))
	}

	indices, err := s.securityClient.GetIndices(ctx)
	if err != nil {
		return logs, err
	}

	var (
		indexNames = make([]string, 0, len(indices))
		indexIDMap = make(map[string]int)
	)

	for i := range indices {
		if indices[i].Exchange == ExchangeNASDAQ {
			indexNames = append(indexNames, indices[i].Name)
		}

		indexIDMap[indices[i].Name] = indices[i].ID
	}

	ohlcvData, err := s.dataProvider.IndexOHLCV(ctx, indexNames)
	if err != nil {
		return logs, err
	}

	for _, indexName := range indexNames {
		ohlcv, ok := ohlcvData[indexName]
		if !ok {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s ohlcv data not found", indexName))
			continue
		}

		payload := &client.IndexStatUpsert{
			IndexID: indexIDMap[indexName],
			Date:    today,
			Open:    ohlcv.Open,
			Close:   ohlcv.Close,
			High:    ohlcv.High,
			Low:     ohlcv.Low,
		}

		if err = s.securityClient.UpsertIndexStat(ctx, payload); err != nil {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s %v", indexName, err))
			continue
		}

		logs.Success = append(logs.Success, fmt.Sprintf("%s %s", indexName, ohlcv))
		ctx.Logger.Info(logs.Success[len(logs.Success)-1])
	}

	return logs, nil
}
