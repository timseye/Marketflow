package outbound

import (
	"context"
	"time"

	"marketflow/internal/domain/models"
)

type CacheRepository interface {
	// Store latest price from ONE exchange
	// Key format: "price:{exchange}:{pair}"
	// TTL: 10 seconds
	SetLatestPrice(ctx context.Context, exchange models.Exchange, pair models.TradingPair, price models.PriceData) error

	// Get latest price from ONE exchange
	GetLatestPrice(ctx context.Context, exchange models.Exchange, pair models.TradingPair) (*models.PriceData, error)

	// Get latest prices from ALL exchanges for a pair
	// Returns map: {Exchange1: PriceData, Exchange2: PriceData, ...}
	GetAllLatestPrices(ctx context.Context, pair models.TradingPair) (map[models.Exchange]models.PriceData, error)

	// Store calculated market stats
	// Key format: "stats:{pair}"
	// TTL: configurable (typically 60 seconds)
	SetMarketStats(ctx context.Context, pair models.TradingPair, stats models.MarketStats, ttl time.Duration) error

	// Get market stats
	GetMarketStats(ctx context.Context, pair models.TradingPair) (*models.MarketStats, error)

	// Verify Redis is alive
	Ping(ctx context.Context) error
}
