package exchange

import (
	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"
)

// CreateTestModeAdapters creates adapters for test mode that generate simulated data
func CreateTestModeAdapters(pairs []models.TradingPair) []outbound.ExchangeListener {
	return []outbound.ExchangeListener{
		NewTestDataAdapter(models.Exchange1, pairs),
		NewTestDataAdapter(models.Exchange2, pairs),
		NewTestDataAdapter(models.Exchange3, pairs),
	}
}

// CreateProductionAdapters creates a single unified adapter for production mode
func CreateProductionAdapters(pairs []models.TradingPair) []outbound.ExchangeListener {
	return []outbound.ExchangeListener{
		NewUnifiedExchangeAdapter(pairs),
	}
}

// CreateLiveAdapter creates a single adapter for live mode
func CreateLiveAdapter(pairs []models.TradingPair) outbound.ExchangeListener {
	return NewUnifiedExchangeAdapter(pairs)
}
