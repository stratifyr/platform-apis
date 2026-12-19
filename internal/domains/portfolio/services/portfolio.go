package services

import (
	"math"
	"math/rand"
	"slices"
	"sync"
	"time"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/portfolio/stores"
	"github.com/stratifyr/platform-apis/internal/domains/security/client"
)

const (
	MaxPortfolios     = 5
	SuggestionBuy     = "BUY"
	SuggestionReplace = "REPLACE"
)

type PortfolioService interface {
	List(ctx *gofr.Context, f *PortfolioFilter) ([]*Portfolio, error)
	GetByID(ctx *gofr.Context, id, userID int) (*Portfolio, error)
	Create(ctx *gofr.Context, payload *PortfolioCreate) (*Portfolio, error)
	Patch(ctx *gofr.Context, id int, payload *PortfolioUpdate) (*Portfolio, error)
	Delete(ctx *gofr.Context, id, userID int) error
}

type PortfolioFilter struct {
	UserID int
}

type Portfolio struct {
	ID          int
	UserID      int
	Name        string
	CashBalance float64
	Invested    float64
	MarketValue float64
	PL          float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Universe    *Universe
	Strategy    *Strategy
	Holdings    []*Holding
}

type Holding struct {
	*UniverseSecurity
	IdealAllocation   float64
	CurrentAllocation float64
	Invested          float64
	MarketValue       float64
	PL                float64
	Suggestions       []*Suggestion
}

type Suggestion struct {
	Type          string
	Quantity      int
	ReplacementID int
}

type PortfolioCreate struct {
	UserID            int
	IndexID           int
	Name              string
	RebalanceInterval int
	NoOfHoldings      int
	CashBalance       float64
	PopulateHoldings  bool
}

type PortfolioUpdate struct {
	UserID        int
	Name          string
	CashBalance   *float64
	AddFunds      float64
	WithdrawFunds float64
}

type portfolioService struct {
	rng                   *rand.Rand
	mu                    sync.Mutex
	securityServiceClient client.SecurityClient
	universeService       UniverseService
	strategyService       StrategyService
	universeSecurityStore stores.UniverseSecurityStore
	store                 stores.PortfolioStore
}

func NewPortfolioService(
	securityServiceClient client.SecurityClient,
	universeService UniverseService,
	strategyService StrategyService,
	universeSecurityStore stores.UniverseSecurityStore,
	store stores.PortfolioStore,
) *portfolioService {
	return &portfolioService{
		rng:                   rand.New(rand.NewSource(time.Now().UnixNano())), //nolint:gosec // shuffle for backtest simulation, not crypto
		mu:                    sync.Mutex{},
		securityServiceClient: securityServiceClient,
		universeService:       universeService,
		strategyService:       strategyService,
		universeSecurityStore: universeSecurityStore,
		store:                 store,
	}
}

func (s *portfolioService) List(ctx *gofr.Context, f *PortfolioFilter) ([]*Portfolio, error) {
	filter := &stores.PortfolioFilter{
		UserID: f.UserID,
	}

	portfolios, err := s.store.Index(ctx, filter, MaxPortfolios, 0)
	if err != nil {
		return nil, err
	}

	var resp = make([]*Portfolio, len(portfolios))

	for i := range portfolios {
		resp[i], err = s.buildResp(ctx, portfolios[i])
		if err != nil {
			return nil, err
		}
	}

	return resp, nil
}

func (s *portfolioService) GetByID(ctx *gofr.Context, id, userID int) (*Portfolio, error) {
	portfolio, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != userID {
		return nil, ErrForbidden
	}

	return s.buildResp(ctx, portfolio)
}

func (s *portfolioService) Create(ctx *gofr.Context, payload *PortfolioCreate) (*Portfolio, error) {
	count, err := s.store.Count(ctx, &stores.PortfolioFilter{UserID: payload.UserID})
	if err != nil {
		return nil, err
	}

	if count >= MaxPortfolios {
		return nil, ErrMaxPortfoliosReached
	}

	model := &stores.Portfolio{
		UserID:      payload.UserID,
		Name:        payload.Name,
		CashBalance: payload.CashBalance,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	portfolio, err := s.store.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	strategy, err := s.createRandomStrategy(ctx, portfolio.ID, payload)
	if err != nil {
		return nil, err
	}

	universe, err := s.createUniverseFromIndex(ctx, portfolio.ID, payload)
	if err != nil {
		return nil, err
	}

	if !payload.PopulateHoldings {
		return s.buildResp(ctx, portfolio)
	}

	return s.populatePortfolioHoldings(ctx, portfolio, universe, strategy)
}

//nolint:gocyclo // field and cash-balance updates are clearer kept in one function
func (s *portfolioService) Patch(ctx *gofr.Context, id int, payload *PortfolioUpdate) (*Portfolio, error) {
	portfolio, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != payload.UserID {
		return nil, ErrForbidden
	}

	if payload.Name != "" {
		portfolio.Name = payload.Name
	}

	if payload.CashBalance != nil {
		portfolio.CashBalance = *payload.CashBalance
	}

	if payload.CashBalance == nil && payload.AddFunds > 0 {
		portfolio.CashBalance += payload.AddFunds
	}

	if payload.CashBalance == nil && payload.WithdrawFunds > 0 {
		portfolio.CashBalance -= payload.WithdrawFunds

		if portfolio.CashBalance < 0 {
			return nil, ErrNotEnoughFunds
		}
	}

	portfolio, err = s.store.Update(ctx, id, portfolio)
	if err != nil {
		return nil, err
	}

	return s.buildResp(ctx, portfolio)
}

func (s *portfolioService) Delete(ctx *gofr.Context, id, userID int) error {
	portfolio, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return err
	}

	if portfolio.UserID != userID {
		return ErrForbidden
	}

	return s.store.Delete(ctx, id)
}

func (s *portfolioService) createUniverseFromIndex(ctx *gofr.Context, portfolioID int, payload *PortfolioCreate) (*Universe, error) {
	indices, err := s.securityServiceClient.GetIndices(ctx)
	if err != nil {
		return nil, err
	}

	if len(indices) == 0 {
		return nil, ErrUnavailableIndices
	}

	idx := 0
	if payload.IndexID != 0 {
		idx = slices.IndexFunc(indices, func(index *client.Index) bool {
			return index.ID == payload.IndexID
		})
	}

	if idx == -1 {
		return nil, ErrIndexNotFound
	}

	index := indices[idx]

	if payload.NoOfHoldings > len(index.Constituents) {
		return nil, ErrNotEnoughSecurities
	}

	cpy := &UniverseCreate{
		UserID:      payload.UserID,
		PortfolioID: portfolioID,
		Name:        index.Name,
		SecurityIDs: make([]int, len(index.Constituents)),
	}

	for i, c := range index.Constituents {
		cpy.SecurityIDs[i] = c.SecurityID
	}

	return s.universeService.Create(ctx, cpy)
}

func (s *portfolioService) createRandomStrategy(ctx *gofr.Context, portfolioID int, payload *PortfolioCreate) (*Strategy, error) {
	metricIDs, err := s.getMetrics(ctx)
	if err != nil {
		return nil, err
	}

	weights := []float64{25, 25, 25, 25}

	if len(metricIDs) < len(weights) {
		return nil, ErrNotEnoughMetricsForStrategy
	}

	s.mu.Lock()
	s.rng.Shuffle(len(metricIDs), func(i, j int) { metricIDs[i], metricIDs[j] = metricIDs[j], metricIDs[i] })
	s.mu.Unlock()

	strategy := &StrategyCreate{
		UserID:            payload.UserID,
		PortfolioID:       portfolioID,
		RebalanceInterval: payload.RebalanceInterval,
		NoOfHoldings:      payload.NoOfHoldings,
		Name:              "Random Strategy",
		StrategyMetrics: make([]*struct {
			MetricID int
			Weight   float64
		}, len(weights)),
	}

	for i := range strategy.StrategyMetrics {
		strategy.StrategyMetrics[i] = &struct {
			MetricID int
			Weight   float64
		}{
			MetricID: metricIDs[i],
			Weight:   weights[i],
		}
	}

	return s.strategyService.Create(ctx, strategy)
}

func (s *portfolioService) populatePortfolioHoldings(
	ctx *gofr.Context,
	portfolio *stores.Portfolio,
	universe *Universe,
	strategy *Strategy,
) (*Portfolio, error) {
	n := strategy.NoOfHoldings

	s.mu.Lock()
	s.rng.Shuffle(len(universe.UniverseSecurities), func(i, j int) {
		universe.UniverseSecurities[i], universe.UniverseSecurities[j] =
			universe.UniverseSecurities[j], universe.UniverseSecurities[i]
	})
	s.mu.Unlock()

	amountPerHolding := 2 * portfolio.CashBalance / float64(n)

	for i := 0; i < n; i++ {
		ltp := universe.UniverseSecurities[i].LTP
		if ltp <= 0 {
			continue
		}

		minPrice := 0.67 * ltp   // max profit +50%
		maxPrice := 1.1111 * ltp // max loss -10%

		s.mu.Lock()
		avgPrice := minPrice + s.rng.Float64()*(maxPrice-minPrice)
		s.mu.Unlock()

		qty := float64(max(1, int(amountPerHolding/ltp)))

		us, err := s.universeSecurityStore.Retrieve(ctx, universe.UniverseSecurities[i].ID)
		if err != nil {
			ctx.Logger.Errorf("failed to retrieve universe security, err: %v", err)

			continue
		}

		us.Quantity = &qty
		us.AveragePrice = &avgPrice
		us.UpdatedAt = time.Now().UTC()

		if _, err = s.universeSecurityStore.Update(ctx, us.ID, us); err != nil {
			ctx.Logger.Errorf("failed to update universe security, err: %v", err)

			continue
		}
	}

	return s.buildResp(ctx, portfolio)
}

func (s *portfolioService) buildResp(ctx *gofr.Context, model *stores.Portfolio) (*Portfolio, error) {
	universe, err := s.universeService.GetByPortfolioID(ctx, model.ID, model.UserID)
	if err != nil {
		return nil, err
	}

	strategy, err := s.strategyService.GetByPortfolioID(ctx, model.ID, model.UserID)
	if err != nil {
		return nil, err
	}

	resp := &Portfolio{
		ID:          model.ID,
		UserID:      model.UserID,
		Name:        model.Name,
		CashBalance: model.CashBalance,
		Invested:    0,
		MarketValue: 0,
		PL:          0,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
		Universe:    universe,
		Strategy:    strategy,
		Holdings:    nil,
	}

	s.bindHoldingDetails(resp)
	s.computeAndSetMarketValue(resp)
	s.sortSecuritiesByZRank(resp)
	s.addSuggestions(resp)

	return resp, nil
}

func (*portfolioService) bindHoldingDetails(portfolio *Portfolio) {
	var holdings []*Holding

	for _, us := range portfolio.Universe.UniverseSecurities {
		if us.Quantity == nil {
			continue
		}

		holdings = append(holdings, &Holding{
			UniverseSecurity:  us,
			IdealAllocation:   100 / float64(portfolio.Strategy.NoOfHoldings),
			CurrentAllocation: 0,
			Invested:          0,
			MarketValue:       0,
			PL:                0,
			Suggestions:       nil,
		})
	}

	portfolio.Holdings = holdings
}

func (*portfolioService) computeAndSetMarketValue(portfolio *Portfolio) {
	var (
		totalInvested    float64
		totalMarketValue float64
	)

	for i := range portfolio.Holdings {
		if portfolio.Holdings[i].Quantity == nil || portfolio.Holdings[i].AveragePrice == nil {
			continue
		}

		qty, avgPrice := *portfolio.Holdings[i].Quantity, *portfolio.Holdings[i].AveragePrice

		portfolio.Holdings[i].Invested = float64(qty) * avgPrice
		portfolio.Holdings[i].MarketValue = float64(qty) * portfolio.Holdings[i].LTP
		portfolio.Holdings[i].PL = portfolio.Holdings[i].MarketValue - portfolio.Holdings[i].Invested

		totalInvested += portfolio.Holdings[i].Invested * portfolio.Holdings[i].ForexRate
		totalMarketValue += portfolio.Holdings[i].MarketValue * portfolio.Holdings[i].ForexRate
	}

	portfolio.Invested = totalInvested
	portfolio.MarketValue = totalMarketValue
	portfolio.PL = totalMarketValue - totalInvested

	for i := range portfolio.Holdings {
		if portfolio.Holdings[i].Quantity == nil || portfolio.Holdings[i].AveragePrice == nil || portfolio.Holdings[i].MarketValue == 0 {
			continue
		}

		portfolio.Holdings[i].CurrentAllocation =
			(portfolio.Holdings[i].MarketValue * portfolio.Holdings[i].ForexRate) /
				(portfolio.MarketValue + portfolio.CashBalance) * 100
	}
}

func (*portfolioService) sortSecuritiesByZRank(portfolio *Portfolio) {
	slices.SortFunc(portfolio.Holdings, func(a, b *Holding) int {
		if a.ZRank > b.ZRank {
			return 1
		}

		return -1
	})
}

func (s *portfolioService) addSuggestions(portfolio *Portfolio) {
	for i := range portfolio.Holdings {
		holding := portfolio.Holdings[i]

		if holding.ZRank > portfolio.Strategy.NoOfHoldings {
			s.addReplacementSuggestion(holding, portfolio)
		}

		if holding.CurrentAllocation < holding.IdealAllocation && portfolio.CashBalance >= holding.LTP {
			s.addBuySuggestion(holding, portfolio)
		}
	}
}

func (*portfolioService) addReplacementSuggestion(holding *Holding, portfolio *Portfolio) {
	var (
		replacementID       int
		replacementLTP      float64
		repacementForexRate float64
		bestRank            int
	)

	for _, us := range portfolio.Universe.UniverseSecurities {
		if us.Quantity == nil && (bestRank == 0 || us.ZRank < bestRank) {
			bestRank = us.ZRank
			replacementID = us.ID
			replacementLTP = us.LTP
			repacementForexRate = us.ForexRate
		}
	}

	if bestRank == 0 {
		return
	}

	num := holding.IdealAllocation * (portfolio.MarketValue - float64(*holding.Quantity)*holding.LTP*holding.ForexRate + portfolio.CashBalance)
	den := (100 - holding.IdealAllocation) * replacementLTP * repacementForexRate

	qty := int(math.Floor(num / den))
	availableCash := holding.MarketValue + portfolio.CashBalance

	possibleQty := int(availableCash / replacementLTP)
	if qty > possibleQty {
		qty = possibleQty
	}

	if qty <= 0 {
		return
	}

	holding.Suggestions = append(holding.Suggestions, &Suggestion{
		Type:          SuggestionReplace,
		Quantity:      qty,
		ReplacementID: replacementID,
	})
}

func (*portfolioService) addBuySuggestion(holding *Holding, portfolio *Portfolio) {
	num := holding.IdealAllocation*(portfolio.MarketValue+portfolio.CashBalance) - 100*holding.MarketValue*holding.ForexRate
	den := 100 * holding.LTP * holding.ForexRate

	qty := int(math.Floor(num / den))

	possibleQty := int(portfolio.CashBalance / (holding.LTP * holding.ForexRate))
	if qty > possibleQty {
		qty = possibleQty
	}

	if qty < 1 {
		return
	}

	holding.Suggestions = append(holding.Suggestions, &Suggestion{
		Type:     SuggestionBuy,
		Quantity: qty,
	})
}

func (s *portfolioService) getMetrics(ctx *gofr.Context) ([]int, error) {
	metrics, err := s.securityServiceClient.GetMetrics(ctx)
	if err != nil {
		return nil, err
	}

	var metricIDs = make([]int, len(metrics))

	for i := range metrics {
		metricIDs[i] = metrics[i].ID
	}

	return metricIDs, nil
}
