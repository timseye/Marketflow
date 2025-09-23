package models

import "time"

type PriceData struct {
	Symbol    string
	Price     float64
	Pair      string
	Timestamp time.Time
}
