package exchanges

import (
	"marketflow/internal/domain/models"
	"marketflow/internal/ports"
)

// CreateTestModeAdapters creates adapters for test mode that generate simulated data
func CreateTestModeAdapters(pairs []models.TradingPair) []ports.ExchangeListener {
	return []ports.ExchangeListener{
		NewTestDataAdapter(models.Exchange1, pairs),
		NewTestDataAdapter(models.Exchange2, pairs),
		NewTestDataAdapter(models.Exchange3, pairs),
	}
}

// CreateProductionAdapters creates a single unified adapter for production mode
func CreateProductionAdapters(pairs []models.TradingPair) []ports.ExchangeListener {
	return []ports.ExchangeListener{
		NewUnifiedExchangeAdapter(pairs),
	}
}

// CreateLiveAdapter creates a single adapter for live mode
func CreateLiveAdapter(pairs []models.TradingPair) ports.ExchangeListener {
	return NewUnifiedExchangeAdapter(pairs)
}
