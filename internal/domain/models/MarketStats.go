package models

import "time"

type MarketStats struct {
	PairName     string
	ExchangeID   string
	Timestamp    time.Time
	AveragePrice float64
	MinPrice     float64
	MaxPrice     float64
}
