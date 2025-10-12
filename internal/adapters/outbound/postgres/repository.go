package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"

	"github.com/jackc/pgx/v5"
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

func (r *Repository) SavePriceData(ctx context.Context, price models.PriceData) error {
	if (price == models.PriceData{}) {
		return errors.New("empty price data")
	}

	ts, err := timestampFromMillis(price.Timestamp)
	if err != nil {
		return fmt.Errorf("invalid timestamp: %w", err)
	}

	query := `
		INSERT INTO price_ticks (pair_name, exchange, price, volume, timestamp)
		VALUES ($1, $2, $3, $4, $5)
	`

	if _, err := r.pool.Exec(ctx, query,
		price.Symbol,
		string(price.Exchange),
		price.Price,
		price.Volume,
		ts,
	); err != nil {
		return fmt.Errorf("failed to save price data: %w", err)
	}

	return nil
}

func (r *Repository) SavePriceDataBatch(ctx context.Context, prices []models.PriceData) error {
	if len(prices) == 0 {
		return nil
	}

	rows := make([][]any, 0, len(prices))
	for i := range prices {
		ts, err := timestampFromMillis(prices[i].Timestamp)
		if err != nil {
			return fmt.Errorf("invalid timestamp at index %d: %w", i, err)
		}

		rows = append(rows, []any{
			prices[i].Symbol,
			string(prices[i].Exchange),
			prices[i].Price,
			prices[i].Volume,
			ts,
		})
	}

	if _, err := r.pool.CopyFrom(ctx,
		pgx.Identifier{"price_ticks"},
		[]string{"pair_name", "exchange", "price", "volume", "timestamp"},
		pgx.CopyFromRows(rows),
	); err != nil {
		return fmt.Errorf("failed to batch insert price data: %w", err)
	}

	return nil
}

func (r *Repository) GetPriceHistory(ctx context.Context, pair models.TradingPair, from, to time.Time) ([]models.PriceData, error) {
	query := `
		SELECT pair_name, exchange, price, volume, timestamp
		FROM price_ticks
		WHERE pair_name = $1 AND timestamp BETWEEN $2 AND $3
		ORDER BY timestamp ASC
	`

	rows, err := r.pool.Query(ctx, query, string(pair), from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query price history: %w", err)
	}
	defer rows.Close()

	var results []models.PriceData
	for rows.Next() {
		var (
			symbol   string
			exchange string
			price    float64
			volume   float64
			ts       time.Time
		)

		if err := rows.Scan(&symbol, &exchange, &price, &volume, &ts); err != nil {
			return nil, fmt.Errorf("failed to scan price history: %w", err)
		}

		results = append(results, models.PriceData{
			Symbol:    symbol,
			Exchange:  models.Exchange(exchange),
			Price:     price,
			Volume:    volume,
			Timestamp: ts.UnixMilli(),
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("price history iteration error: %w", err)
	}

	return results, nil
}

func (r *Repository) GetLatestPrices(ctx context.Context, pair models.TradingPair) (map[models.Exchange]models.PriceData, error) {
	query := `
		SELECT DISTINCT ON (exchange) pair_name, exchange, price, volume, timestamp
		FROM price_ticks
		WHERE pair_name = $1
		ORDER BY exchange, timestamp DESC
	`

	rows, err := r.pool.Query(ctx, query, string(pair))
	if err != nil {
		return nil, fmt.Errorf("failed to query latest prices: %w", err)
	}
	defer rows.Close()

	result := make(map[models.Exchange]models.PriceData)

	for rows.Next() {
		var (
			symbol   string
			exchange string
			price    float64
			volume   float64
			ts       time.Time
		)

		if err := rows.Scan(&symbol, &exchange, &price, &volume, &ts); err != nil {
			return nil, fmt.Errorf("failed to scan latest price: %w", err)
		}

		exch := models.Exchange(exchange)
		result[exch] = models.PriceData{
			Symbol:    symbol,
			Exchange:  exch,
			Price:     price,
			Volume:    volume,
			Timestamp: ts.UnixMilli(),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("latest prices iteration error: %w", err)
	}

	return result, nil
}

func (r *Repository) DeletePriceDataBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	commandTag, err := r.pool.Exec(ctx, `DELETE FROM price_ticks WHERE timestamp < $1`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old price data: %w", err)
	}

	return commandTag.RowsAffected(), nil
}

func timestampFromMillis(ms int64) (time.Time, error) {
	if ms <= 0 {
		return time.Time{}, fmt.Errorf("timestamp must be > 0 (got %d)", ms)
	}
	return time.UnixMilli(ms).UTC(), nil
}
