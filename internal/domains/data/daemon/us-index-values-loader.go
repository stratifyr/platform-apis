package daemon

import (
	"fmt"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/data/providers"
	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type usIndexValuesLoader struct {
	dataProvider   providers.USProvider
	securityClient client.SecurityClient
}

func NewUsIndexValuesLoader(dataProvider providers.USProvider, securityClient client.SecurityClient) Processor {
	return &usIndexValuesLoader{dataProvider: dataProvider, securityClient: securityClient}
}

func (l *usIndexValuesLoader) Do(ctx *gofr.Context) (logs *services.Logs, err error) {
	logs = initializeJobLogs("load_us_index_values")
	defer func() { recordJobCompletionLogs(logs, err) }()

	indexNames := []string{"NASDAQ 100"}

	valuesMap, err := l.dataProvider.IndexValue(ctx, indexNames)
	if err != nil {
		return logs, err
	}

	for _, indexName := range indexNames {
		value, ok := valuesMap[indexName]
		if !ok {
			logs.Errors = append(logs.Errors, fmt.Sprintf("%s value not found", indexName))
			continue
		}

		payload := &client.IndexUpsert{Name: indexName, Value: value}

		if err = l.securityClient.UpsertIndex(ctx, payload); err != nil {
			logs.Errors = append(logs.Errors, fmt.Sprint(indexName, err))
			continue
		}

		logs.Success = append(logs.Success, fmt.Sprintf("%s {val=%0.2f}", indexName, value))
		ctx.Logger.Info(logs.Success[len(logs.Success)-1])
	}

	return logs, nil
}
