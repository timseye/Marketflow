package exchanges

import (
	"marketflow/internal/domain/models"
	"marketflow/internal/ports"
)

// CreateTestModeAdapters creates adapters for test mode that generate simulated data
func CreateTestModeAdapters(pairs []models.TradingPair) []ports.ExchangeListener {
	return []ports.ExchangeListener{
		NewTestDataAdapter(models.ExchangeBinance, pairs),
		NewTestDataAdapter(models.ExchangeBybit, pairs),
		NewTestDataAdapter(models.ExchangeCoinbase, pairs),
	}
}

// CreateProductionAdapters creates adapters for production mode that connect to real exchange simulators
func CreateProductionAdapters(pairs []models.TradingPair) []ports.ExchangeListener {
	return []ports.ExchangeListener{
		NewBinanceAdapter(pairs),  // Port 40101
		NewBybitAdapter(pairs),    // Port 40102
		NewCoinbaseAdapter(pairs), // Port 40103
	}
}
