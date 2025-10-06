package models

import "time"

type SystemHealth struct {
	Status         HealthStatus           `json:"status"`
	Mode           Mode                   `json:"mode"`
	RedisConnected bool                   `json:"redisconnected"`
	DBConnected    bool                   `json:"dbconnected"`
	Exchanges      []ExchangeHealthReport `json:"exchanges"`
	Uptime         time.Duration          `json:"uptime"`
}

type ExchangeHealthReport struct {
	ExchangeID string         `json:"exchangeid"`
	Health     ExchangeHealth `json:"health"`
}
type Mode string

const (
	ModeLive Mode = "live"
	ModeTest Mode = "test"
)
