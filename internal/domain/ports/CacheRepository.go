package ports

import (
	"context"
	"marketflow/internal/domain/models"
)

type CacheRepository interface {
	// 1. Store latest price from an exchange
	SetLatestPrice(exchange models.Exchange, pair models.TradingPair, price models.PriceData) error

	// 2. Get latest price from ONE exchange
	GetLatestPrice(exchange models.Exchange, pair models.TradingPair) (*models.PriceData, error)

	// 3. Get latest prices from ALL exchanges for a pair
	GetAllLatestPrices(pair models.TradingPair) (map[models.Exchange]models.PriceData, error)

	// 4. Store aggregated market stats (calculated every minute)
	SetMarketStats(pair models.TradingPair, stats models.MarketStats) error

	// 5. Get market stats for API response
	GetMarketStats(pair models.TradingPair) (*models.MarketStats, error)

	// 6. Health check
	Ping(ctx context.Context) error
}
