package postgres

import (
	"context"
	"fmt"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository implements storage_repository interface
type Repository struct {
	pool *pgxpool.Pool
}

var _ outbound.StorageRepository = (*Repository)(nil)

func NewRepository(ctx context.Context, connString string) (*Repository, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Repository{pool: pool}, nil
}

func (r *Repository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *Repository) Close() {
	r.pool.Close()
}

func (r *Repository) SaveMarketStats(ctx context.Context, stats models.MarketStats) error {
	query := `
        INSERT INTO market_stats (pair_name, exchange, timestamp, average_price, min_price, max_price)
        VALUES ($1, $2, $3, $4, $5, $6)
    `

	_, err := r.pool.Exec(ctx, query,
		stats.PairName,
		stats.ExchangeID,
		stats.Timestamp,
		stats.AveragePrice,
		stats.MinPrice,
		stats.MaxPrice,
	)

	if err != nil {
		return fmt.Errorf("failed to save market stats: %w", err)
	}

	return nil
}

func (r *Repository) CreateTables(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS market_stats (
			id SERIAL PRIMARY KEY,
			pair_name VARCHAR(20) NOT NULL,
			exchange VARCHAR(20) NOT NULL,
			timestamp TIMESTAMP NOT NULL,
			average_price DECIMAL(20, 8) NOT NULL,
			min_price DECIMAL(20, 8) NOT NULL,
			max_price DECIMAL(20, 8) NOT NULL
		);
		
		CREATE INDEX IF NOT EXISTS idx_market_stats_pair ON market_stats(pair_name);
		CREATE INDEX IF NOT EXISTS idx_market_stats_exchange ON market_stats(exchange);
		CREATE INDEX IF NOT EXISTS idx_market_stats_timestamp ON market_stats(timestamp);
		CREATE INDEX IF NOT EXISTS idx_market_stats_composite ON market_stats(pair_name, exchange, timestamp);
	`

	_, err := r.pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	return nil
}

func (r *Repository) SavePriceData(ctx context.Context, price models.PriceData) error {
	return nil // Not used - only aggregated stats stored
}

func (r *Repository) SavePriceDataBatch(ctx context.Context, prices []models.PriceData) error {
	return nil // Not used - only aggregated stats stored
}

func (r *Repository) GetPriceHistory(ctx context.Context, pair models.TradingPair, from, to time.Time) ([]models.PriceData, error) {
	return nil, nil // Use Redis for this
}

func (r *Repository) GetLatestPrices(ctx context.Context, pair models.TradingPair) (map[models.Exchange]models.PriceData, error) {
	return nil, nil // Use Redis for this
}
