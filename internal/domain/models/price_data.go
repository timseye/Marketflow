package models

type PriceData struct {
	Symbol    string   `json:"symbol"`
	Price     float64  `json:"price"`
	Timestamp int64    `json:"timestamp"`
	Exchange  Exchange `json:"exchange"`
	Volume    float64  `json:"volume"`
}
