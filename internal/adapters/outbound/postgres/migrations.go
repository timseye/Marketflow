package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Migrations wraps schema setup helpers executed during startup.
type Migrations struct {
	pool *pgxpool.Pool
}

// NewMigrations constructs a migrations helper bound to a pool.
func NewMigrations(pool *pgxpool.Pool) *Migrations {
	return &Migrations{pool: pool}
}

// Apply runs the minimal set of schema statements required by the storage adapter.
func (m *Migrations) Apply(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS price_ticks (
			id BIGSERIAL PRIMARY KEY,
			pair_name VARCHAR(20) NOT NULL,
			exchange VARCHAR(20) NOT NULL,
			price NUMERIC(20, 8) NOT NULL,
			volume NUMERIC(20, 8) NOT NULL,
			timestamp TIMESTAMPTZ NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_price_ticks_pair_ts ON price_ticks(pair_name, timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_price_ticks_pair_exchange_ts ON price_ticks(pair_name, exchange, timestamp DESC)`,
		`CREATE TABLE IF NOT EXISTS market_stats (
			id BIGSERIAL PRIMARY KEY,
			pair_name VARCHAR(20) NOT NULL,
			exchange VARCHAR(20) NOT NULL,
			timestamp TIMESTAMPTZ NOT NULL,
			average_price NUMERIC(20, 8) NOT NULL,
			min_price NUMERIC(20, 8) NOT NULL,
			max_price NUMERIC(20, 8) NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_market_stats_pair ON market_stats(pair_name)`,
		`CREATE INDEX IF NOT EXISTS idx_market_stats_exchange ON market_stats(exchange)`,
		`CREATE INDEX IF NOT EXISTS idx_market_stats_timestamp ON market_stats(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_market_stats_composite ON market_stats(pair_name, exchange, timestamp DESC)`,
	}

	for _, stmt := range statements {
		if _, err := m.pool.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("apply migration: %w", err)
		}
	}

	return nil
}
