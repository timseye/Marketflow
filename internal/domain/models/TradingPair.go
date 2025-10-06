package models

type TradingPair string

const (
	PairBTCUSDT  TradingPair = "BTCUSDT"
	PairDOGEUSDT TradingPair = "DOGEUSDT"
	PairTONUSDT  TradingPair = "TONUSDT"
	PairSOLUSDT  TradingPair = "SOLUSDT"
	PairETHUSDT  TradingPair = "ETHUSDT"
)

func (tp TradingPair) IsValid() bool {
	switch tp {
	case PairBTCUSDT, PairETHUSDT, PairSOLUSDT, PairDOGEUSDT, PairTONUSDT:
		return true
	default:
		return false
	}
}

func AllTradingPairs() []TradingPair {
	return []TradingPair{
		PairBTCUSDT,
		PairETHUSDT,
		PairSOLUSDT,
		PairDOGEUSDT,
		PairTONUSDT,
	}
}
