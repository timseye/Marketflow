package outbound

import (
	"context"
	"time"

	"marketflow/internal/domain/models"
)

type StorageRepository interface {
	// Save a single price data point
	SavePriceData(ctx context.Context, price models.PriceData) error

	// Batch insert multiple price data points (more efficient)
	SavePriceDataBatch(ctx context.Context, prices []models.PriceData) error

	// Save aggregated market stats (calculated every minute)
	SaveMarketStats(ctx context.Context, stats models.MarketStats) error

	// Query historical prices (for analytics/API)
	GetPriceHistory(ctx context.Context, pair models.TradingPair, from, to time.Time) ([]models.PriceData, error)

	// Get latest prices from database (fallback when Redis is down)
	GetLatestPrices(ctx context.Context, pair models.TradingPair) (map[models.Exchange]models.PriceData, error)

	// Delete price data older than provided timestamp
	DeletePriceDataBefore(ctx context.Context, cutoff time.Time) (int64, error)

	// Health check
	Ping(ctx context.Context) error
}
