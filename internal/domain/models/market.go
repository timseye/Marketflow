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

type PriceData struct {
	Symbol    string   `json:"symbol"`
	Price     float64  `json:"price"`
	Timestamp int64    `json:"timestamp"`
	Exchange  Exchange `json:"exchange"`
	Volume    float64  `json:"volume"`
}
