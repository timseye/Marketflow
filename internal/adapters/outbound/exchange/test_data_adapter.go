package exchange

import (
	"context"
	"math/rand"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"
)

// TestDataAdapter generates simulated trading data for testing purposes
type TestDataAdapter struct {
	pairs      []models.TradingPair
	exchange   models.Exchange
	basePrice  map[models.TradingPair]float64
	volatility float64
	rng        *rand.Rand
}

var _ outbound.ExchangeListener = (*TestDataAdapter)(nil)

// NewTestDataAdapter creates a new test data generator
func NewTestDataAdapter(exchange models.Exchange, pairs []models.TradingPair) *TestDataAdapter {
	basePrices := map[models.TradingPair]float64{
		models.PairBTCUSDT:  100000.0,
		models.PairETHUSDT:  3000.0,
		models.PairSOLUSDT:  200.0,
		models.PairDOGEUSDT: 0.30,
		models.PairTONUSDT:  4.0,
	}

	return &TestDataAdapter{
		pairs:      pairs,
		exchange:   exchange,
		basePrice:  basePrices,
		volatility: 0.02,
		rng:        rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Start implements outbound.ExchangeListener
func (t *TestDataAdapter) Start(ctx context.Context, out chan<- models.PriceData) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			for _, pair := range t.pairs {
				priceData := t.generatePriceData(pair)
				select {
				case out <- priceData:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
		}
	}
}

// generatePriceData creates simulated price data with realistic price movements
func (t *TestDataAdapter) generatePriceData(pair models.TradingPair) models.PriceData {
	basePrice := t.basePrice[pair]
	if basePrice == 0 {
		basePrice = 100.0
	}

	change := t.rng.NormFloat64() * t.volatility * basePrice
	newPrice := basePrice + change

	if newPrice <= 0 {
		newPrice = basePrice * 0.01
	}

	t.basePrice[pair] = newPrice

	volume := 0.1 + t.rng.Float64()*9.9

	return models.PriceData{
		Exchange:  t.exchange,
		Symbol:    string(pair),
		Price:     newPrice,
		Volume:    volume,
		Timestamp: time.Now().UnixMilli(), // Use milliseconds consistently
	}
}
