package stores

import "gofr.dev/pkg/gofr"

type MetricStore interface {
	List(ctx *gofr.Context) []*Metric
}

type Metric struct {
	ID        int
	Type      MetricType
	Period    int
	Indicator MetricIndicator
}

type metricStore struct{}

func NewMetricStore() *metricStore {
	return &metricStore{}
}

func (*metricStore) List(_ *gofr.Context) []*Metric {
	metrics := []*Metric{
		{ID: 101, Type: SMA, Period: 10, Indicator: Trend},
		{ID: 102, Type: SMA, Period: 20, Indicator: Trend},
		{ID: 103, Type: SMA, Period: 50, Indicator: Trend},
		{ID: 104, Type: SMA, Period: 100, Indicator: Trend},
		{ID: 105, Type: SMA, Period: 200, Indicator: Trend},

		{ID: 201, Type: ROC, Period: 10, Indicator: Momentum},
		{ID: 202, Type: ROC, Period: 20, Indicator: Momentum},
		{ID: 203, Type: ROC, Period: 50, Indicator: Momentum},
		{ID: 204, Type: ROC, Period: 100, Indicator: Momentum},
		{ID: 205, Type: ROC, Period: 200, Indicator: Momentum},

		{ID: 301, Type: ATR, Period: 10, Indicator: Volatility},
		{ID: 302, Type: ATR, Period: 20, Indicator: Volatility},
		{ID: 303, Type: ATR, Period: 50, Indicator: Volatility},
		{ID: 304, Type: ATR, Period: 100, Indicator: Volatility},
		{ID: 305, Type: ATR, Period: 200, Indicator: Volatility},

		{ID: 401, Type: VMA, Period: 10, Indicator: Volume},
		{ID: 402, Type: VMA, Period: 20, Indicator: Volume},
		{ID: 403, Type: VMA, Period: 50, Indicator: Volume},
		{ID: 404, Type: VMA, Period: 100, Indicator: Volume},
		{ID: 405, Type: VMA, Period: 200, Indicator: Volume},
	}

	return metrics
}
