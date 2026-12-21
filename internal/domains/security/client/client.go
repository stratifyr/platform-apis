package client

import (
	"fmt"
	"sort"
	"time"

	"github.com/vmihailenco/msgpack/v5"
	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/security/handlers"
	"github.com/stratifyr/platform-apis/internal/domains/security/services"
	"github.com/stratifyr/platform-apis/internal/domains/security/stores"
)

const clientCacheTTL = 1 * time.Hour

type (
	Metric           = handlers.Metric
	Security         = handlers.Security
	MarketData       = handlers.MarketData
	MarketDataMetric = handlers.MarketDataMetric
	Index            = handlers.Index
	IndexMarketData  = handlers.IndexMarketData
)

type SecurityUpsert struct {
	Exchange        string
	ISIN            string
	Symbol          string
	Industry        string
	Name            string
	Image           string
	LTP             float64
	Volume          int
	FreeFloatShares int
}

type ExchangeUpsert struct {
	Name      string
	Currency  string
	ForexRate float64
}

type IndexUpsert struct {
	Exchange    string
	Name        string
	Value       float64
	SecurityIDs []int
}

type SecurityStatUpsert struct {
	SecurityID int
	Date       time.Time
	Open       float64
	Close      float64
	High       float64
	Low        float64
	Volume     int
}

type IndexStatUpsert struct {
	IndexID int
	Date    time.Time
	Open    float64
	Close   float64
	High    float64
	Low     float64
}

type SecurityClient interface {
	GetMarketDays(ctx *gofr.Context, exchange string, startDate, endDate time.Time) ([]time.Time, error)
	GetMetrics(ctx *gofr.Context) ([]*Metric, error)
	GetSecurities(ctx *gofr.Context) ([]*Security, error)
	GetHistoricalData(ctx *gofr.Context, securityID int) ([]*MarketData, error)
	GetIndices(ctx *gofr.Context) ([]*Index, error)
	GetIndexHistoricalData(ctx *gofr.Context, indexID int) ([]*IndexMarketData, error)
	UpsertSecurity(ctx *gofr.Context, payload *SecurityUpsert) error
	UpsertExchange(ctx *gofr.Context, payload *ExchangeUpsert) error
	UpsertIndex(ctx *gofr.Context, payload *IndexUpsert) error
	UpsertSecurityStat(ctx *gofr.Context, payload *SecurityStatUpsert) error
	UpsertIndexStat(ctx *gofr.Context, payload *IndexStatUpsert) error
}

type securityClient struct {
	marketDayService    services.MarketDayService
	metricService       services.MetricService
	exchangeService     services.ExchangeService
	securityService     services.SecurityService
	indexService        services.IndexService
	securityStatService services.SecurityStatService
	indexStatService    services.IndexStatService
}

func NewSecurityClient() *securityClient {
	metricStore := stores.NewMetricStore()
	exchangeStore := stores.NewExchangeStore()
	securityStore := stores.NewSecurityStore()
	marketHolidayStore := stores.NewMarketHolidayStore()
	securityStatStore := stores.NewSecurityStatStore()
	securityMetricStore := stores.NewSecurityMetricStore()
	indexConstituentStore := stores.NewIndexConstituentStore()
	indexStatStore := stores.NewIndexStatStore()
	indexStore := stores.NewIndexStore(indexConstituentStore)

	metricService := services.NewMetricService(metricStore)
	exchangeService := services.NewExchangeService(exchangeStore)
	marketDayService := services.NewMarketDayService(exchangeService, marketHolidayStore)
	securityMetricService := services.NewSecurityMetricService(marketDayService, metricService,
		securityStatStore, securityMetricStore, securityStore)
	securityService := services.NewSecurityService(marketDayService, securityMetricService,
		exchangeService, securityStatStore, securityStore)
	securityStatService := services.NewSecurityStatService(marketDayService, securityStatStore, securityStore)
	indexService := services.NewIndexService(marketDayService, securityService,
		exchangeService, indexStatStore, indexStore)
	indexStatService := services.NewIndexStatService(marketDayService, indexStatStore, indexStore)

	return &securityClient{
		marketDayService:    marketDayService,
		metricService:       metricService,
		exchangeService:     exchangeService,
		securityService:     securityService,
		indexService:        indexService,
		securityStatService: securityStatService,
		indexStatService:    indexStatService,
	}
}

func (c *securityClient) GetMarketDays(ctx *gofr.Context, exchange string,
	startDate, endDate time.Time) ([]time.Time, error) {
	days, _, err := c.marketDayService.List(ctx, &services.MarketDayFilter{
		Exchange: exchange,
		DateBetween: &struct {
			StartDate time.Time
			EndDate   time.Time
		}{StartDate: startDate, EndDate: endDate},
	})
	if err != nil {
		ctx.Logger.Errorf("failed to get market days for exchange %s: %v", exchange, err)

		return nil, err
	}

	marketDays := make([]time.Time, len(days))

	for i := range days {
		marketDays[i], _ = time.Parse(time.DateOnly, days[i].Format(time.DateOnly))
	}

	sort.Slice(marketDays, func(i, j int) bool { return marketDays[i].Before(marketDays[j]) })

	return marketDays, nil
}

func (c *securityClient) GetMetrics(ctx *gofr.Context) ([]*Metric, error) {
	metrics := c.metricService.List(ctx)

	resp := make([]*handlers.Metric, len(metrics))

	for i := range metrics {
		resp[i] = new(handlers.Metric).FromModel(metrics[i])
	}

	return resp, nil
}

func (c *securityClient) GetSecurities(ctx *gofr.Context) ([]*Security, error) {
	if resp, ok := getCache[[]*handlers.Security](ctx, stores.SecuritiesClientCacheKey); ok {
		return resp, nil
	}

	securities, err := c.securityService.List(ctx)
	if err != nil {
		ctx.Logger.Errorf("failed to get securities: %v", err)

		return nil, err
	}

	resp := make([]*handlers.Security, len(securities))

	for i := range securities {
		resp[i] = new(handlers.Security).FromModel(securities[i])
	}

	setCache(ctx, stores.SecuritiesClientCacheKey, resp)

	return resp, nil
}

func (c *securityClient) GetHistoricalData(ctx *gofr.Context, securityID int) ([]*MarketData, error) {
	key := fmt.Sprintf(stores.HistoricalDataClientCacheKey, securityID)

	if resp, ok := getCache[[]*handlers.MarketData](ctx, key); ok {
		return resp, nil
	}

	historicalData, err := c.securityService.GetHistoricalData(ctx, securityID)
	if err != nil {
		ctx.Logger.Errorf("failed to get historical data for security %d: %v", securityID, err)

		return nil, err
	}

	resp := make([]*handlers.MarketData, len(historicalData))

	for i := range historicalData {
		resp[i] = new(handlers.MarketData).FromModel(historicalData[i])
	}

	setCache(ctx, key, resp)

	return resp, nil
}

func (c *securityClient) GetIndices(ctx *gofr.Context) ([]*Index, error) {
	indices, err := c.indexService.List(ctx)
	if err != nil {
		ctx.Logger.Errorf("failed to get indices: %v", err)

		return nil, err
	}

	resp := make([]*handlers.Index, len(indices))

	for i := range indices {
		resp[i] = new(handlers.Index).FromModel(indices[i])
	}

	return resp, nil
}

func (c *securityClient) GetIndexHistoricalData(ctx *gofr.Context, indexID int) ([]*IndexMarketData, error) {
	key := fmt.Sprintf(stores.IndexHistoricalDataClientCacheKey, indexID)

	if resp, ok := getCache[[]*handlers.IndexMarketData](ctx, key); ok {
		return resp, nil
	}

	historicalData, err := c.indexService.GetHistoricalData(ctx, indexID)
	if err != nil {
		ctx.Logger.Errorf("failed to get historical data for index %d: %v", indexID, err)

		return nil, err
	}

	resp := make([]*handlers.IndexMarketData, len(historicalData))

	for i := range historicalData {
		resp[i] = new(handlers.IndexMarketData).FromModel(historicalData[i])
	}

	setCache(ctx, key, resp)

	return resp, nil
}

func (c *securityClient) UpsertSecurity(ctx *gofr.Context, payload *SecurityUpsert) error {
	_, err := c.securityService.Upsert(ctx, &services.SecurityUpsert{
		Exchange:        payload.Exchange,
		ISIN:            payload.ISIN,
		Symbol:          payload.Symbol,
		Industry:        payload.Industry,
		Name:            payload.Name,
		Image:           payload.Image,
		LTP:             payload.LTP,
		Volume:          payload.Volume,
		FreeFloatShares: payload.FreeFloatShares,
	})
	if err != nil {
		ctx.Logger.Errorf("failed to upsert security %s: %v", payload.Symbol, err)

		return err
	}

	return nil
}

func (c *securityClient) UpsertExchange(ctx *gofr.Context, payload *ExchangeUpsert) error {
	_, err := c.exchangeService.Upsert(ctx, &services.ExchangeUpsert{
		Name:      payload.Name,
		Currency:  payload.Currency,
		ForexRate: payload.ForexRate,
	})
	if err != nil {
		ctx.Logger.Errorf("failed to upsert exchange %s: %v", payload.Name, err)

		return err
	}

	return nil
}

func (c *securityClient) UpsertIndex(ctx *gofr.Context, payload *IndexUpsert) error {
	_, err := c.indexService.Upsert(ctx, &services.IndexUpsert{
		Exchange:    payload.Exchange,
		Name:        payload.Name,
		Value:       payload.Value,
		SecurityIDs: payload.SecurityIDs,
	})
	if err != nil {
		ctx.Logger.Errorf("failed to upsert index %s: %v", payload.Name, err)

		return err
	}

	return nil
}

func (c *securityClient) UpsertSecurityStat(ctx *gofr.Context, payload *SecurityStatUpsert) error {
	_, err := c.securityStatService.Upsert(ctx, &services.SecurityStatUpsert{
		SecurityID: payload.SecurityID,
		Date:       payload.Date,
		Open:       payload.Open,
		Close:      payload.Close,
		High:       payload.High,
		Low:        payload.Low,
		Volume:     payload.Volume,
	})
	if err != nil {
		ctx.Logger.Errorf("failed to upsert security stat %d: %v", payload.SecurityID, err)

		return err
	}

	return nil
}

func (c *securityClient) UpsertIndexStat(ctx *gofr.Context, payload *IndexStatUpsert) error {
	_, err := c.indexStatService.Upsert(ctx, &services.IndexStatUpsert{
		IndexID: payload.IndexID,
		Date:    payload.Date,
		Open:    payload.Open,
		Close:   payload.Close,
		High:    payload.High,
		Low:     payload.Low,
	})
	if err != nil {
		ctx.Logger.Errorf("failed to upsert index stat %d: %v", payload.IndexID, err)

		return err
	}

	return nil
}

func getCache[T any](ctx *gofr.Context, key string) (T, bool) {
	var value T

	bytes, err := ctx.Redis.Get(ctx, key).Bytes()
	if err != nil {
		return value, false
	}

	if err = msgpack.Unmarshal(bytes, &value); err != nil {
		ctx.Logger.Warnf("failed to unmarshal cache, key: %s, err: %v", key, err)
		return value, false
	}

	return value, true
}

func setCache(ctx *gofr.Context, key string, value any) {
	bytes, err := msgpack.Marshal(value)
	if err != nil {
		ctx.Logger.Warnf("failed to marshal cache, key: %s, err: %v", key, err)
		return
	}

	if err = ctx.Redis.SetEx(ctx, key, bytes, clientCacheTTL).Err(); err != nil {
		ctx.Logger.Warnf("failed to set cache, key: %s, err: %v", key, err)
	}
}
