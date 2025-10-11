package models

import "time"

// Exchange represents the exchange name (exchange1, exchange2, exchange3)
type Exchange string

const (
	Exchange1 Exchange = "exchange1"
	Exchange2 Exchange = "exchange2"
	Exchange3 Exchange = "exchange3"
)

func (e Exchange) IsValid() bool {
	switch e {
	case Exchange1, Exchange2, Exchange3:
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
