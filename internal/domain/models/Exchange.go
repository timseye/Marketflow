package models

import "time"

type Exchange struct {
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
