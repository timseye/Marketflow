package models

type PriceData struct {
	Symbol    string  `json:"symbol"`
	Price     float64 `json:"price"`
	Pair      string  `json:"pair"`
	Timestamp int64   `json:"timestamp"`
}
