package models

import "time"

// Exchange represents the exchange name (binance, bybit, coinbase)
type Exchange string

const (
	ExchangeBinance  Exchange = "binance"
	ExchangeBybit    Exchange = "bybit"
	ExchangeCoinbase Exchange = "coinbase"
)

func (e Exchange) IsValid() bool {
	switch e {
	case ExchangeBinance, ExchangeBybit, ExchangeCoinbase:
		return true
	default:
		return false
	}
}

// ExchangeInfo represents metadata about an exchange
type ExchangeInfo struct {
	Id     string         `json:"id"`
	Name   string         `json:"name"`
	Health ExchangeHealth `json:"exchangehealth"`
	// Endpoint Endpoint       `json:"endpoint"`
}

type ExchangeHealth struct {
	Status    HealthStatus
	CheckedAt time.Time
}

type HealthStatus string

const (
	HealthStatusUnknown  HealthStatus = "unknown"
	HealthStatusHealthy  HealthStatus = "healthy"
	HealthStatusDegraded HealthStatus = "degraded"
	HealthStatusDown     HealthStatus = "down"
)
