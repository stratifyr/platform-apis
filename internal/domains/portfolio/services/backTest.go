package services

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/http/response"

	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

const (
	sttCharges            = 0.001 // 0.1%
	slippageFactor        = 0.005 // 0.5%
	marketDayLookbackDays = 7
	maxBackTestYears      = 3
	snapshotReserve       = 2
	benchMarkCount        = 5
	overWeightFactor      = 1.4 // 40% DRIFT
	underWeightFactor     = 1

	tradeTypeBuy  = "BUY"
	tradeTypeSell = "SELL"

	actionEntry = "ENTRY"
	actionExit  = "EXIT"
	actionAdd   = "ADD"
	navBase     = 100.0
	percentBase = 100.0

	currencyINR = "INR"
)

type BackTestService interface {
	Create(ctx *gofr.Context, payload *BackTestCreate) (*BackTest, error)
	Download(ctx *gofr.Context, payload *BackTestCreate) (*response.File, error)
}

type BackTestCreate struct {
	UserID      int
	PortfolioID int
	Buffer      int
	StartDate   time.Time
	EndDate     time.Time
}

type BackTest struct {
	StartDate         time.Time
	EndDate           time.Time
	NoOfHoldings      int
	Buffer            int
	RebalanceInterval int
	TradeDays         int
	Trades            int
	Investment        float64
	STT               float64
	CashBalance       float64
	Value             float64
	PL                float64
	NAV               float64
	Currency          string
	BenchMarks        []*BenchMark
	Snapshots         []*Snapshot
}

type Snapshot struct {
	Date        time.Time
	CashBalance float64
	Trades      []*Trade
	STT         float64
	Invested    float64
	Value       float64
	PL          float64
	NAV         float64
	Holdings    []*SnapShotHolding
	BenchMarks  []*BenchMark
}

type Trade struct {
	SNO      int
	Action   string
	Trade    string
	Symbol   string
	ZRank    int
	Quantity int
	Price    float64
	STT      float64
	Reason   string
}

type BenchMark struct {
	IndexID   int
	Name      string
	Value     float64
	PL        float64
	NAV       float64
	baseClose float64
}

type SnapShotHolding struct {
	SecurityID int
	Symbol     string
	Quantity   int
	AvgPrice   float64
	LTP        float64
	PL         float64
	ZRank      int
	Streak     int
}

type BackTestDates struct {
	Initial     time.Time
	InitialPrev time.Time
	Rebalance   []time.Time
	Prev        []time.Time
	End         time.Time
	EndPrev     time.Time
}

type backTestService struct {
	securityServiceClient client.SecurityClient
	portfolioService      PortfolioService
}

func NewBackTestService(
	securityServiceClient client.SecurityClient,
	portfolioService PortfolioService,
) *backTestService {
	return &backTestService{
		securityServiceClient: securityServiceClient,
		portfolioService:      portfolioService,
	}
}

func (s *backTestService) Create(ctx *gofr.Context, payload *BackTestCreate) (*BackTest, error) {
	portfolio, err := s.portfolioService.GetByID(ctx, payload.PortfolioID, payload.UserID)
	if err != nil {
		return nil, err
	}

	return s.backTest(ctx, portfolio, payload.Buffer, payload.StartDate, payload.EndDate)
}

func (s *backTestService) Download(ctx *gofr.Context, payload *BackTestCreate) (*response.File, error) {
	portfolio, err := s.portfolioService.GetByID(ctx, payload.PortfolioID, payload.UserID)
	if err != nil {
		return nil, err
	}

	backTest, err := s.backTest(ctx, portfolio, payload.Buffer, payload.StartDate, payload.EndDate)
	if err != nil {
		return nil, err
	}

	pdfBuff, err := s.buildPDF(backTest, portfolio)
	if err != nil {
		return nil, err
	}

	return &response.File{Content: pdfBuff.Bytes(), ContentType: "application/pdf"}, nil
}

func (s *backTestService) backTest(ctx *gofr.Context, portfolio *Portfolio, buffer int, start, end time.Time) (*BackTest, error) {
	if start.AddDate(maxBackTestYears, 0, 0).Before(end) {
		return nil, ErrBackTestRangeTooLong
	}

	interval := portfolio.Strategy.RebalanceInterval
	exchange := s.getExchange(portfolio)

	marketDays, err := s.securityServiceClient.GetMarketDays(ctx, exchange, start.AddDate(0, 0, -marketDayLookbackDays), end)
	if err != nil {
		return nil, err
	}

	dates, err := s.getBackTestDates(marketDays, start, interval)
	if err != nil {
		return nil, err
	}

	benchMarks, err := s.getBenchMarks(ctx, exchange)
	if err != nil {
		return nil, err
	}

	bt := &BackTest{
		StartDate:         start,
		EndDate:           end,
		Investment:        100000 * float64(portfolio.Strategy.NoOfHoldings),
		NoOfHoldings:      portfolio.Strategy.NoOfHoldings,
		RebalanceInterval: interval,
		Buffer:            buffer,
		Currency:          s.getCurrency(portfolio),
		Snapshots:         make([]*Snapshot, 0, len(dates.Rebalance)+snapshotReserve),
		BenchMarks:        benchMarks,
	}

	securities, err := s.getSecurities(ctx, portfolio.Universe, dates.allDays())
	if err != nil {
		return nil, err
	}

	benchMarkIndices, err := s.getBenchMarkIndices(ctx, benchMarks, dates.allDays())
	if err != nil {
		return nil, err
	}

	universes, securityRanks := s.getUniverses(portfolio, dates.rankDays(), securities)

	s.addInitialSnap(ctx, bt, dates.Initial, securities[dates.Initial], universes[dates.InitialPrev], benchMarkIndices[dates.Initial])

	for i := range dates.Rebalance {
		s.addRebalanceSnap(ctx, bt, dates.Rebalance[i], securities[dates.Rebalance[i]],
			universes[dates.Prev[i]], securityRanks[dates.Prev[i]], benchMarkIndices[dates.Rebalance[i]])
	}

	if lastSnap := bt.Snapshots[len(bt.Snapshots)-1]; !lastSnap.Date.Equal(dates.End) {
		s.addEndSnap(ctx, bt, dates.End, securities[dates.End], securityRanks[dates.EndPrev], benchMarkIndices[dates.End])
	}

	bt.StartDate = start
	bt.EndDate = end
	bt.TradeDays = len(bt.Snapshots)

	s.addNAV(bt)

	return bt, nil
}

func (*backTestService) getExchange(portfolio *Portfolio) string {
	exchange := "NSE"

	if len(portfolio.Universe.UniverseSecurities) > 0 {
		exchange = portfolio.Universe.UniverseSecurities[0].Exchange
	}

	return exchange
}

func (*backTestService) getCurrency(portfolio *Portfolio) string {
	for _, security := range portfolio.Universe.UniverseSecurities {
		if security.Currency != "" {
			return strings.ToUpper(security.Currency)
		}
	}

	return currencyINR
}

func (*backTestService) getBackTestDates(marketDays []time.Time, start time.Time, interval int) (*BackTestDates, error) {
	startIdx := slices.IndexFunc(marketDays, func(day time.Time) bool { return !day.Before(start) })
	if startIdx == -1 {
		return nil, ErrNoMarketDaysInRange
	}

	if startIdx == 0 {
		return nil, ErrNoPriorMarketDay
	}

	lastIdx := len(marketDays) - 1

	if lastIdx > startIdx && marketDays[lastIdx].Format(time.DateOnly) == time.Now().Format(time.DateOnly) {
		lastIdx--
	}

	dates := &BackTestDates{
		Initial:     marketDays[startIdx],
		InitialPrev: marketDays[startIdx-1],
		End:         marketDays[lastIdx],
		EndPrev:     marketDays[lastIdx-1],
		Rebalance:   make([]time.Time, 0),
		Prev:        make([]time.Time, 0),
	}

	for i := startIdx + interval; i <= lastIdx; i += interval {
		dates.Rebalance = append(dates.Rebalance, marketDays[i])
		dates.Prev = append(dates.Prev, marketDays[i-1])
	}

	return dates, nil
}

func (*backTestService) getUniverses(
	portfolio *Portfolio,
	dates []time.Time,
	securitiesMap map[time.Time]map[int]*client.MarketData,
) (universeMap map[time.Time]*Universe, securityRanksMap map[time.Time]map[int]int) {
	universeMap = make(map[time.Time]*Universe)
	securityRanksMap = make(map[time.Time]map[int]int)

	for _, date := range dates {
		universe := portfolio.Universe.rebuildForMarketData(securitiesMap[date])

		universeMap[date] = universe

		securityRanksMap[date] = make(map[int]int, len(universe.UniverseSecurities))
		for _, us := range universe.UniverseSecurities {
			securityRanksMap[date][us.SecurityID] = us.ZRank
		}
	}

	return universeMap, securityRanksMap
}

func (s *backTestService) getBenchMarks(ctx *gofr.Context, exchange string) ([]*BenchMark, error) {
	indices, err := s.securityServiceClient.GetIndices(ctx)
	if err != nil {
		return nil, err
	}

	benchMarks := make([]*BenchMark, 0, benchMarkCount)

	for _, index := range indices {
		if index.Exchange != exchange {
			continue
		}

		benchMarks = append(benchMarks, &BenchMark{
			IndexID: index.ID,
			Name:    s.prettifyIndexName(index.Name),
		})

		if len(benchMarks) == benchMarkCount {
			break
		}
	}

	if len(benchMarks) == 0 {
		return nil, ErrUnavailableIndices
	}

	return benchMarks, nil
}

func (s *backTestService) getSecurities(
	ctx *gofr.Context,
	universe *Universe,
	dates []time.Time,
) (map[time.Time]map[int]*client.MarketData, error) {
	var securitiesMap = make(map[time.Time]map[int]*client.MarketData)

	needed := make(map[time.Time]struct{}, len(dates))

	for _, date := range dates {
		securitiesMap[date] = make(map[int]*client.MarketData)
		needed[date] = struct{}{}
	}

	fetched := make(map[int]struct{}, len(universe.UniverseSecurities))

	load := func(id int) error {
		if _, ok := fetched[id]; ok {
			return nil
		}

		fetched[id] = struct{}{}

		historicalData, err := s.securityServiceClient.GetHistoricalData(ctx, id)
		if err != nil {
			return err
		}

		for _, data := range historicalData {
			date, _ := time.Parse(time.DateOnly, data.Date)

			if _, ok := needed[date]; !ok {
				continue
			}

			securitiesMap[date][id] = data
		}

		return nil
	}

	for _, us := range universe.UniverseSecurities {
		if err := load(us.SecurityID); err != nil {
			return nil, err
		}
	}

	return securitiesMap, nil
}

func (s *backTestService) getBenchMarkIndices(
	ctx *gofr.Context,
	benchMarks []*BenchMark,
	dates []time.Time,
) (map[time.Time]map[int]*client.IndexMarketData, error) {
	var benchMarkSecuritiesMap = make(map[time.Time]map[int]*client.IndexMarketData)

	needed := make(map[time.Time]struct{}, len(dates))

	for _, date := range dates {
		benchMarkSecuritiesMap[date] = make(map[int]*client.IndexMarketData)
		needed[date] = struct{}{}
	}

	for _, b := range benchMarks {
		historicalData, err := s.securityServiceClient.GetIndexHistoricalData(ctx, b.IndexID)
		if err != nil {
			return nil, err
		}

		for _, data := range historicalData {
			date, _ := time.Parse(time.DateOnly, data.Date)

			if _, ok := needed[date]; !ok {
				continue
			}

			benchMarkSecuritiesMap[date][b.IndexID] = data
		}
	}

	return benchMarkSecuritiesMap, nil
}

func (s *backTestService) addInitialSnap(
	ctx *gofr.Context,
	bt *BackTest,
	t time.Time,
	securitiesT map[int]*client.MarketData,
	universeTPrev *Universe,
	benchMarkIndicesT map[int]*client.IndexMarketData,
) {
	n := bt.NoOfHoldings
	snap := &Snapshot{
		Date:        t,
		CashBalance: float64(n) * 100000,
		Holdings:    make([]*SnapShotHolding, 0, n),
		Trades:      make([]*Trade, 0),
	}

	alloc := snap.CashBalance / float64(n)

	for i := 0; i < n; i++ {
		sPrev := universeTPrev.UniverseSecurities[i]
		sT := securitiesT[sPrev.SecurityID]

		executionPrice, ok := s.getExecutionPrice(sPrev.SecurityID, tradeTypeBuy, securitiesT)
		if !ok {
			ctx.Logger.Warnf("skipping %s due to missing OHLC data %s", sPrev.Symbol, t)
			continue
		}

		qty := buyQty(alloc, executionPrice)
		cost := float64(qty) * executionPrice
		stt := cost * sttCharges

		snap.STT += stt
		snap.CashBalance -= cost + stt
		snap.Trades = append(snap.Trades, &Trade{
			SNO:      i + 1,
			Action:   actionEntry,
			Trade:    tradeTypeBuy,
			Symbol:   sPrev.Symbol,
			ZRank:    sPrev.ZRank,
			Quantity: qty,
			Price:    executionPrice,
			STT:      stt,
			Reason:   "Initial position",
		})
		bt.Trades++

		snap.Holdings = append(snap.Holdings, &SnapShotHolding{
			SecurityID: sPrev.SecurityID,
			Symbol:     sPrev.Symbol,
			Quantity:   qty,
			AvgPrice:   executionPrice,
			LTP:        sT.Close,
			PL:         (sT.Close - executionPrice) / executionPrice * percentBase,
			ZRank:      sPrev.ZRank,
			Streak:     0,
		})
	}

	for _, h := range snap.Holdings {
		snap.Invested += float64(h.Quantity) * h.AvgPrice
		snap.Value += float64(h.Quantity) * h.LTP
	}

	snap.PL = (snap.Value - snap.Invested) / snap.Invested * percentBase

	for j := range bt.BenchMarks {
		b, ok := benchMarkIndicesT[bt.BenchMarks[j].IndexID]
		if !ok || b == nil || b.Close <= 0 {
			continue
		}

		bt.BenchMarks[j].baseClose = b.Close
		bt.BenchMarks[j].Value = b.Close
	}

	snap.BenchMarks = deepCopyBenchmarks(bt.BenchMarks)
	bt.Snapshots = append(bt.Snapshots, snap)
	bt.STT += snap.STT
	bt.Value = snap.Value
	bt.CashBalance = snap.CashBalance
	bt.PL = (bt.Value + bt.CashBalance - bt.Investment) / bt.Investment * percentBase
	bt.BenchMarks = deepCopyBenchmarks(snap.BenchMarks)
}

func (s *backTestService) addRebalanceSnap(
	ctx *gofr.Context,
	bt *BackTest,
	t time.Time,
	securitiesT map[int]*client.MarketData,
	universePrev *Universe,
	ranksTPrev map[int]int,
	benchMarkIndicesT map[int]*client.IndexMarketData,
) {
	prev := bt.Snapshots[len(bt.Snapshots)-1]
	curr := &Snapshot{
		Date:        t,
		CashBalance: prev.CashBalance,
		Holdings:    deepCopyHoldings(prev.Holdings),
		Trades:      make([]*Trade, 0),
	}

	for _, h := range curr.Holdings {
		sT := securitiesT[h.SecurityID]
		h.LTP = sT.Close
		h.ZRank = ranksTPrev[h.SecurityID]
	}

	var tradeCount int

	s.exitRankBreaches(bt, securitiesT, curr, &tradeCount)
	s.buyReplacements(ctx, bt, t, securitiesT, universePrev, curr, &tradeCount)
	s.trimOverWeights(bt, securitiesT, curr, &tradeCount)
	s.addUnderWeights(bt, securitiesT, curr, &tradeCount)

	for _, h := range curr.Holdings {
		sT := securitiesT[h.SecurityID]
		h.LTP = sT.Close
		h.PL = (h.LTP - h.AvgPrice) / h.AvgPrice * percentBase
		curr.Invested += float64(h.Quantity) * h.AvgPrice
		curr.Value += float64(h.Quantity) * h.LTP
	}

	curr.PL = (curr.Value - curr.Invested) / curr.Invested * percentBase
	s.sortHoldingsByRank(curr.Holdings)
	s.addBenchmarksSnap(bt, curr, benchMarkIndicesT)

	bt.Snapshots = append(bt.Snapshots, curr)
	bt.STT += curr.STT
	bt.Value = curr.Value
	bt.CashBalance = curr.CashBalance
	bt.PL = (bt.Value + bt.CashBalance - bt.Investment) / bt.Investment * percentBase
	bt.BenchMarks = deepCopyBenchmarks(curr.BenchMarks)
}

func (s *backTestService) addEndSnap(
	ctx *gofr.Context,
	bt *BackTest,
	t time.Time,
	securitiesT map[int]*client.MarketData,
	ranksTPrev map[int]int,
	benchMarkIndicesT map[int]*client.IndexMarketData,
) {
	lastSnap := bt.Snapshots[len(bt.Snapshots)-1]
	endSnap := &Snapshot{
		Date:        t,
		CashBalance: lastSnap.CashBalance,
		Holdings:    deepCopyHoldings(lastSnap.Holdings),
		BenchMarks:  deepCopyBenchmarks(lastSnap.BenchMarks),
	}

	for _, h := range endSnap.Holdings {
		sT := securitiesT[h.SecurityID]
		if sT == nil {
			ctx.Logger.Errorf("market data not found for %s %s", h.Symbol, t.Format(time.DateOnly))
			return
		}

		h.ZRank = ranksTPrev[h.SecurityID]
		h.LTP = sT.Close
		h.PL = (h.LTP - h.AvgPrice) / h.AvgPrice * percentBase
		endSnap.Invested += float64(h.Quantity) * h.AvgPrice
		endSnap.Value += float64(h.Quantity) * h.LTP
	}

	endSnap.PL = (endSnap.Value - endSnap.Invested) / endSnap.Invested * percentBase
	s.sortHoldingsByRank(endSnap.Holdings)
	s.addBenchmarksSnap(bt, endSnap, benchMarkIndicesT)

	bt.Snapshots = append(bt.Snapshots, endSnap)
	bt.STT += endSnap.STT
	bt.Value = endSnap.Value
	bt.CashBalance = endSnap.CashBalance
	bt.PL = (bt.Value + bt.CashBalance - bt.Investment) / bt.Investment * percentBase
	bt.BenchMarks = deepCopyBenchmarks(endSnap.BenchMarks)
}

func (s *backTestService) exitRankBreaches(
	bt *BackTest,
	securitiesT map[int]*client.MarketData,
	curr *Snapshot,
	tradeCount *int,
) {
	newHoldings := make([]*SnapShotHolding, 0)

	for _, h := range curr.Holdings {
		if h.ZRank <= bt.NoOfHoldings+bt.Buffer {
			h.Streak += bt.RebalanceInterval
			newHoldings = append(newHoldings, h)

			continue
		}

		*tradeCount++
		executionPrice, _ := s.getExecutionPrice(h.SecurityID, tradeTypeSell, securitiesT)
		sellValue := float64(h.Quantity) * executionPrice
		stt := sellValue * sttCharges
		curr.STT += stt
		curr.CashBalance += sellValue - stt
		curr.Trades = append(curr.Trades, &Trade{
			SNO:      *tradeCount,
			Action:   actionExit,
			Trade:    tradeTypeSell,
			Symbol:   h.Symbol,
			ZRank:    h.ZRank,
			Quantity: h.Quantity,
			Price:    executionPrice,
			STT:      stt,
			Reason:   fmt.Sprintf("Rank breach (%d > %d)", h.ZRank, bt.NoOfHoldings+bt.Buffer),
		})
		bt.Trades++
	}

	curr.Holdings = newHoldings
}

func (s *backTestService) buyReplacements(
	ctx *gofr.Context,
	bt *BackTest,
	t time.Time,
	securitiesT map[int]*client.MarketData,
	universePrev *Universe,
	curr *Snapshot,
	tradeCount *int,
) {
	needed := bt.NoOfHoldings - len(curr.Holdings)
	if needed == 0 {
		return
	}

	var (
		totalValue = curr.CashBalance
		held       = make(map[int]bool)
	)

	for _, h := range curr.Holdings {
		totalValue += float64(h.Quantity) * h.LTP
		held[h.SecurityID] = true
	}

	alloc := totalValue / float64(bt.NoOfHoldings)

	for _, sPrev := range universePrev.UniverseSecurities {
		if held[sPrev.SecurityID] {
			continue
		}

		if needed == 0 {
			break
		}

		executionPrice, ok := s.getExecutionPrice(sPrev.SecurityID, tradeTypeBuy, securitiesT)
		if !ok {
			ctx.Logger.Warnf("skipping %s due to missing OHLC data %s", sPrev.Symbol, t)
			continue
		}

		qty := buyQty(alloc, executionPrice)

		possibleQty := int(curr.CashBalance / executionPrice)
		if qty > possibleQty {
			qty = possibleQty
		}

		cost := float64(qty) * executionPrice
		stt := cost * sttCharges

		if qty == 0 {
			continue
		}

		*tradeCount++
		curr.STT += stt
		curr.CashBalance -= cost + stt
		curr.Trades = append(curr.Trades, &Trade{
			SNO:      *tradeCount,
			Action:   actionEntry,
			Trade:    tradeTypeBuy,
			Symbol:   sPrev.Symbol,
			ZRank:    sPrev.ZRank,
			Quantity: qty,
			Price:    executionPrice,
			STT:      stt,
			Reason:   fmt.Sprintf("Replacement rank %d", sPrev.ZRank),
		})
		bt.Trades++
		held[sPrev.SecurityID] = true
		needed--

		curr.Holdings = append(curr.Holdings, &SnapShotHolding{
			SecurityID: sPrev.SecurityID,
			Symbol:     sPrev.Symbol,
			Quantity:   qty,
			AvgPrice:   executionPrice,
			LTP:        executionPrice,
			ZRank:      sPrev.ZRank,
			Streak:     0,
		})
	}
}

func (s *backTestService) trimOverWeights(
	bt *BackTest,
	securitiesT map[int]*client.MarketData,
	curr *Snapshot,
	tradeCount *int,
) {
	var totalValue = curr.CashBalance
	for _, h := range curr.Holdings {
		totalValue += float64(h.Quantity) * h.LTP
	}

	idealAlloc := totalValue / float64(bt.NoOfHoldings)
	allocUpperLimit := idealAlloc * overWeightFactor

	for _, h := range curr.Holdings {
		value := float64(h.Quantity) * h.LTP
		if value < allocUpperLimit {
			continue
		}

		sellQty := int((value - idealAlloc) / h.LTP)
		if sellQty <= 0 {
			continue
		}

		if sellQty > h.Quantity {
			sellQty = h.Quantity
		}

		h.Quantity -= sellQty
		*tradeCount++
		executionPrice, _ := s.getExecutionPrice(h.SecurityID, tradeTypeSell, securitiesT)
		sellValue := float64(sellQty) * executionPrice
		stt := sellValue * sttCharges
		curr.STT += stt
		curr.CashBalance += sellValue - stt
		curr.Trades = append(curr.Trades, &Trade{
			SNO:      *tradeCount,
			Action:   "TRIM",
			Trade:    tradeTypeSell,
			Symbol:   h.Symbol,
			ZRank:    h.ZRank,
			Quantity: sellQty,
			Price:    executionPrice,
			STT:      stt,
			Reason:   fmt.Sprintf("Overweight %.2f%% > %.2f%%", (value/totalValue)*percentBase, (allocUpperLimit/totalValue)*percentBase),
		})
		bt.Trades++
	}
}

func (s *backTestService) addUnderWeights(
	bt *BackTest,
	securitiesT map[int]*client.MarketData,
	curr *Snapshot,
	tradeCount *int,
) {
	var totalValue = curr.CashBalance
	for _, h := range curr.Holdings {
		totalValue += float64(h.Quantity) * h.LTP
	}

	idealAlloc := totalValue / float64(bt.NoOfHoldings)
	allocLowerLimit := idealAlloc * underWeightFactor

	for _, h := range curr.Holdings {
		value := float64(h.Quantity) * h.LTP
		if value > allocLowerLimit {
			continue
		}

		qty := buyQty(allocLowerLimit-value, h.LTP)

		possibleQty := int(curr.CashBalance / h.LTP)
		if qty > possibleQty {
			qty = possibleQty
		}

		if qty <= 0 {
			continue
		}

		*tradeCount++
		newQty := h.Quantity + qty
		executionPrice, _ := s.getExecutionPrice(h.SecurityID, tradeTypeBuy, securitiesT)
		h.AvgPrice = ((float64(h.Quantity) * h.AvgPrice) + (float64(qty) * executionPrice)) / float64(newQty)
		h.Quantity = newQty
		buyValue := float64(qty) * executionPrice
		stt := buyValue * sttCharges
		curr.STT += stt
		curr.CashBalance -= buyValue + stt
		curr.Trades = append(curr.Trades, &Trade{
			SNO:      *tradeCount,
			Action:   actionAdd,
			Trade:    tradeTypeBuy,
			Symbol:   h.Symbol,
			ZRank:    h.ZRank,
			Quantity: qty,
			Price:    executionPrice,
			STT:      stt,
			Reason:   fmt.Sprintf("Underweight %.2f%% < %.2f%%", (value/totalValue)*percentBase, (allocLowerLimit/totalValue)*percentBase),
		})
		bt.Trades++
	}
}

func (*backTestService) sortHoldingsByRank(holdings []*SnapShotHolding) {
	slices.SortFunc(holdings, func(a, b *SnapShotHolding) int {
		if a.ZRank > b.ZRank {
			return 1
		}

		return -1
	})
}

func (s *backTestService) addBenchmarksSnap(bt *BackTest, curr *Snapshot, benchMarkSecuritiesT map[int]*client.IndexMarketData) {
	for j := range bt.BenchMarks {
		b, ok := benchMarkSecuritiesT[bt.BenchMarks[j].IndexID]
		if !ok || b == nil || bt.BenchMarks[j].baseClose <= 0 {
			continue
		}

		bt.BenchMarks[j].Value = b.Close
		bt.BenchMarks[j].PL = s.benchmarkPL(bt.BenchMarks[j].baseClose, b.Close)
	}

	curr.BenchMarks = deepCopyBenchmarks(bt.BenchMarks)
}

func (*backTestService) getExecutionPrice(securityID int, action string, securitiesT map[int]*client.MarketData) (float64, bool) {
	sT, ok := securitiesT[securityID]
	if !ok {
		return 0, false
	}

	if sT == nil {
		return 0, false
	}

	price := sT.Open

	if action == tradeTypeBuy {
		return price + price*slippageFactor, true
	}

	return price - price*slippageFactor, true
}

func (d *BackTestDates) allDays() []time.Time {
	days := make([]time.Time, 0, 2*len(d.Rebalance)+snapshotReserve*2)
	days = append(days, d.Initial, d.InitialPrev, d.End, d.EndPrev)
	days = append(days, d.Rebalance...)
	days = append(days, d.Prev...)

	return days
}

func (d *BackTestDates) rankDays() []time.Time {
	days := make([]time.Time, 0, len(d.Prev)+snapshotReserve)
	days = append(days, d.InitialPrev, d.EndPrev)
	days = append(days, d.Prev...)

	return days
}

func (*backTestService) prettifyIndexName(name string) string {
	words := strings.Fields(name)

	for i, word := range words {
		runes := []rune(strings.ToLower(word))
		runes[0] = unicode.ToUpper(runes[0])
		words[i] = string(runes)
	}

	return strings.Join(words, " ")
}

func (s *backTestService) addNAV(bt *BackTest) {
	if bt.Investment <= 0 || len(bt.Snapshots) == 0 {
		return
	}

	for i, snap := range bt.Snapshots {
		snap.NAV = s.normalizedNAV(i, snap.Value+snap.CashBalance, bt.Investment)

		for _, b := range snap.BenchMarks {
			if b.baseClose <= 0 {
				continue
			}

			b.NAV = s.normalizedNAV(i, b.Value, b.baseClose)
		}
	}

	last := bt.Snapshots[len(bt.Snapshots)-1]

	bt.NAV = last.NAV
	bt.BenchMarks = deepCopyBenchmarks(last.BenchMarks)
}

func (*backTestService) normalizedNAV(index int, total, investment float64) float64 {
	if index == 0 {
		return navBase
	}

	return total / investment * navBase
}

func (*backTestService) benchmarkPL(baseClose, level float64) float64 {
	if baseClose <= 0 {
		return 0
	}

	return (level/baseClose - 1) * percentBase
}

func deepCopyHoldings(src []*SnapShotHolding) []*SnapShotHolding {
	dst := make([]*SnapShotHolding, len(src))
	for i, h := range src {
		c := *h
		dst[i] = &c
	}

	return dst
}

func deepCopyBenchmarks(src []*BenchMark) []*BenchMark {
	dst := make([]*BenchMark, len(src))
	for i, h := range src {
		c := *h
		dst[i] = &c
	}

	return dst
}

func buyQty(capital, price float64) int {
	if price <= 0 {
		return 0
	}

	return int(capital / price)
}
