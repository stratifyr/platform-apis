package daemon

import (
	"fmt"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/data/providers"
	"github.com/stratifyr/platform-apis/internal/domains/data/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

type indexValuesLoader struct {
	dataProvider   providers.Provider
	securityClient client.SecurityClient
}

func NewIndexValuesLoader(dataProvider providers.Provider, securityClient client.SecurityClient) Processor {
	return &indexValuesLoader{dataProvider: dataProvider, securityClient: securityClient}
}

func (l *indexValuesLoader) Do(ctx *gofr.Context) (logs *services.Logs, err error) {
	logs = initializeJobLogs("load_index_values")
	defer func() { recordJobCompletionLogs(logs, err) }()

	indices, err := l.securityClient.GetIndices(ctx)
	if err != nil {
		return logs, err
	}

	var (
		indexNames = make([]string, 0, len(indices))
	)

	for i := range indices {
		if indices[i].Exchange == ExchangeNSE {
			indexNames = append(indexNames, indices[i].Name)
		}
	}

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
