package services

import (
	"slices"
	"time"

	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/platform-apis/internal/domains/portfolio/stores"
)

type UniverseSecurityService interface {
	Create(ctx *gofr.Context, payload *UniverseSecurityCreate) (*UniverseSecurity, error)
	Patch(ctx *gofr.Context, id int, payload *UniverseSecurityUpdate) (*UniverseSecurity, error)
	Delete(ctx *gofr.Context, id, userID int) error
}

type UniverseSecurity struct {
	ID            int
	UniverseID    int
	SecurityID    int
	Symbol        string
	Industry      string
	Name          string
	Image         string
	LTP           float64
	PreviousClose float64
	ZRank         int
	ZScore        float64
	Quantity      *float64
	AveragePrice  *float64
	Exchange      string
	Currency      string
	ForexRate     float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Metrics       []*Metric
}

type Metric struct {
	ID               int
	MetricID         int
	Name             string
	Type             string
	Weight           float64
	Value            float64
	NormalizedValue  float64
	ZNormalizedValue float64
}

type UniverseSecurityCreate struct {
	UserID       int
	UniverseID   int
	SecurityID   int
	Quantity     *float64
	AveragePrice *float64
}

type UniverseSecurityUpdate struct {
	UserID           int
	Quantity         *float64
	AveragePrice     *float64
	RemoveHolding    bool
	BuyQty           float64
	BuyPrice         float64
	SellQty          float64
	SellPrice        float64
	ExitPrice        float64
	ReplacementID    int
	ReplacementQty   float64
	ReplacementPrice float64
}

type universeSecurityService struct {
	universeService UniverseService
	portfolioStore  stores.PortfolioStore
	universeStore   stores.UniverseStore
	store           stores.UniverseSecurityStore
}

func NewUniverseSecurityService(universeService UniverseService, portfolioStore stores.PortfolioStore,
	universeStore stores.UniverseStore, store stores.UniverseSecurityStore) *universeSecurityService {
	return &universeSecurityService{
		universeService: universeService,
		portfolioStore:  portfolioStore,
		universeStore:   universeStore,
		store:           store,
	}
}

func (s *universeSecurityService) Create(ctx *gofr.Context, payload *UniverseSecurityCreate) (*UniverseSecurity, error) {
	universe, err := s.universeStore.Retrieve(ctx, payload.UniverseID)
	if err != nil {
		return nil, err
	}

	portfolio, err := s.portfolioStore.Retrieve(ctx, universe.PortfolioID)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != payload.UserID {
		return nil, ErrForbidden
	}

	model := &stores.UniverseSecurity{
		UniverseID:   payload.UniverseID,
		SecurityID:   payload.SecurityID,
		Quantity:     payload.Quantity,
		AveragePrice: payload.AveragePrice,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	universeSecurity, err := s.store.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return s.buildResp(ctx, universeSecurity, portfolio.UserID)
}

//nolint:gocyclo // trading logic branches are clearer inline, extracting hurts readability
func (s *universeSecurityService) Patch(ctx *gofr.Context, id int, payload *UniverseSecurityUpdate) (*UniverseSecurity, error) {
	universeSecurity, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return nil, err
	}

	universe, err := s.universeService.GetByID(ctx, universeSecurity.UniverseID, payload.UserID)
	if err != nil {
		return nil, err
	}

	portfolio, err := s.portfolioStore.Retrieve(ctx, universe.PortfolioID)
	if err != nil {
		return nil, err
	}

	if portfolio.UserID != payload.UserID {
		return nil, ErrForbidden
	}

	if payload.Quantity != nil {
		universeSecurity.Quantity = payload.Quantity
	}

	if payload.AveragePrice != nil {
		universeSecurity.AveragePrice = payload.AveragePrice
	}

	if payload.RemoveHolding {
		universeSecurity.Quantity = nil
		universeSecurity.AveragePrice = nil
	}

	tradeAmount, err := s.applyTrade(ctx, payload, universeSecurity)
	if err != nil {
		return nil, err
	}

	idx := slices.IndexFunc(universe.UniverseSecurities, func(us *UniverseSecurity) bool {
		return us.ID == id
	})

	tradeAmount *= universe.UniverseSecurities[idx].ForexRate

	if tradeAmount > 0 && tradeAmount > portfolio.CashBalance {
		return nil, ErrNotEnoughCashToBuyUnits
	}

	portfolio.CashBalance -= tradeAmount
	portfolio.UpdatedAt = time.Now().UTC()
	universeSecurity.UpdatedAt = time.Now().UTC()

	_, err = s.portfolioStore.Update(ctx, portfolio.ID, portfolio)
	if err != nil {
		return nil, err
	}

	universeSecurity, err = s.store.Update(ctx, id, universeSecurity)
	if err != nil {
		return nil, err
	}

	return s.buildResp(ctx, universeSecurity, payload.UserID)
}

func (s *universeSecurityService) Delete(ctx *gofr.Context, id, userID int) error {
	universeSecurity, err := s.store.Retrieve(ctx, id)
	if err != nil {
		return err
	}

	universe, err := s.universeStore.Retrieve(ctx, universeSecurity.UniverseID)
	if err != nil {
		return err
	}

	portfolio, err := s.portfolioStore.Retrieve(ctx, universe.PortfolioID)
	if err != nil {
		return err
	}

	if portfolio.UserID != userID {
		return ErrForbidden
	}

	if universeSecurity.Quantity != nil && *universeSecurity.Quantity != 0 {
		return ErrExitHoldingsFirst
	}

	err = s.store.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

//nolint:gocyclo // three independent trade branches are clearer kept together
func (s *universeSecurityService) applyTrade(
	ctx *gofr.Context,
	payload *UniverseSecurityUpdate,
	model *stores.UniverseSecurity,
) (float64, error) {
	var tradeAmount float64

	if payload.BuyQty != 0 && payload.BuyPrice != 0 {
		tradeAmount += s.applyBuy(payload, model)
	}

	if payload.SellQty != 0 && payload.SellPrice != 0 {
		amount, err := s.applySell(payload, model)
		if err != nil {
			return 0, err
		}

		tradeAmount += amount
	}

	if payload.ExitPrice != 0 && payload.ReplacementID != 0 && payload.ReplacementQty != 0 && payload.ReplacementPrice != 0 {
		amount, err := s.applyExitAndReplace(ctx, payload, model)
		if err != nil {
			return 0, err
		}

		tradeAmount += amount
	}

	return tradeAmount, nil
}

func (*universeSecurityService) applyBuy(payload *UniverseSecurityUpdate, model *stores.UniverseSecurity) float64 {
	currentQty := 0.0
	if model.Quantity != nil {
		currentQty = *model.Quantity
	}

	newQty := currentQty + payload.BuyQty

	currentAvgPrice := 0.0
	if model.AveragePrice != nil {
		currentAvgPrice = *model.AveragePrice
	}

	newAvgPrice := (float64(currentQty)*currentAvgPrice + float64(payload.BuyQty)*payload.BuyPrice) / float64(newQty)

	model.Quantity = &newQty
	model.AveragePrice = &newAvgPrice

	return float64(payload.BuyQty) * payload.BuyPrice
}

func (*universeSecurityService) applySell(payload *UniverseSecurityUpdate, model *stores.UniverseSecurity) (float64, error) {
	currentQty := 0.0
	if model.Quantity != nil {
		currentQty = *model.Quantity
	}

	if payload.SellQty > currentQty {
		return 0, ErrSellExceedsHolding
	}

	newQty := currentQty - payload.SellQty

	model.Quantity = &newQty
	if newQty == 0 {
		model.Quantity = nil
		model.AveragePrice = nil
	}

	return -float64(payload.SellQty) * payload.SellPrice, nil
}

func (s *universeSecurityService) applyExitAndReplace(
	ctx *gofr.Context,
	payload *UniverseSecurityUpdate,
	model *stores.UniverseSecurity,
) (float64, error) {
	currentQty := 0.0
	if model.Quantity != nil {
		currentQty = *model.Quantity
	}

	model.Quantity = nil
	model.AveragePrice = nil

	replacement, err := s.store.Retrieve(ctx, payload.ReplacementID)
	if err != nil {
		return 0, err
	}

	replacement.Quantity = &payload.ReplacementQty
	replacement.AveragePrice = &payload.ReplacementPrice

	if _, err = s.store.Update(ctx, payload.ReplacementID, replacement); err != nil {
		return 0, err
	}

	return float64(payload.ReplacementQty)*payload.ReplacementPrice - float64(currentQty)*payload.ExitPrice, nil
}

func (s *universeSecurityService) buildResp(ctx *gofr.Context, model *stores.UniverseSecurity, userID int) (*UniverseSecurity, error) {
	universe, err := s.universeService.GetByID(ctx, model.UniverseID, userID)
	if err != nil {
		return nil, err
	}

	idx := slices.IndexFunc(universe.UniverseSecurities, func(us *UniverseSecurity) bool {
		return us.ID == model.ID
	})

	return universe.UniverseSecurities[idx], nil
}
