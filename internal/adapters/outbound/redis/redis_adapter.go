package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"

	"github.com/redis/go-redis/v9"
)

const (
	priceTTL          = time.Minute
	historyWindow     = time.Minute
	historyMaxEntries = 120
)

type RedisAdapter struct {
	client *redis.Client
}

var _ outbound.CacheRepository = (*RedisAdapter)(nil)

func NewRedisAdapter(addr string) *RedisAdapter {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	return &RedisAdapter{
		client: client,
	}
}

// SetLatestPrice stores the latest price for a specific exchange and pair
// Key format: "price:{exchange}:{pair}"
// TTL: 1 minute
func (r *RedisAdapter) SetLatestPrice(ctx context.Context, exchange models.Exchange, pair models.TradingPair, price models.PriceData) error {
	key := fmt.Sprintf("price:%s:%s", exchange, pair)

	data, err := json.Marshal(price)
	if err != nil {
		return fmt.Errorf("failed to marshal price data: %w", err)
	}

	if err := r.client.Set(ctx, key, data, priceTTL).Err(); err != nil {
		return fmt.Errorf("failed to set price in redis: %w", err)
	}

	historyKey := fmt.Sprintf("price_history:%s:%s", exchange, pair)
	if err := r.client.ZAdd(ctx, historyKey, redis.Z{Score: float64(price.Timestamp), Member: data}).Err(); err != nil {
		return fmt.Errorf("failed to push price history in redis: %w", err)
	}

	cutoff := fmt.Sprintf("(%d", time.Now().Add(-historyWindow).UnixMilli())
	if err := r.client.ZRemRangeByScore(ctx, historyKey, "-inf", cutoff).Err(); err != nil {
		return fmt.Errorf("failed to prune price history: %w", err)
	}

	card, err := r.client.ZCard(ctx, historyKey).Result()
	if err != nil {
		return fmt.Errorf("failed to inspect price history size: %w", err)
	}

	end := card - historyMaxEntries - 1
	if end >= 0 {
		if err := r.client.ZRemRangeByRank(ctx, historyKey, 0, end).Err(); err != nil {
			return fmt.Errorf("failed to cap price history: %w", err)
		}
	}

	if err := r.client.Expire(ctx, historyKey, historyWindow).Err(); err != nil {
		return fmt.Errorf("failed to set price history ttl: %w", err)
	}

	return nil
}

// GetLatestPrice retrieves the latest price for a specific exchange and pair
func (r *RedisAdapter) GetLatestPrice(ctx context.Context, exchange models.Exchange, pair models.TradingPair) (*models.PriceData, error) {
	key := fmt.Sprintf("price:%s:%s", exchange, pair)

	data, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get price from redis: %w", err)
	}

	var price models.PriceData
	if err := json.Unmarshal([]byte(data), &price); err != nil {
		return nil, fmt.Errorf("failed to unmarshal price data: %w", err)
	}

	return &price, nil
}

// GetAllLatestPrices retrieves latest prices from all exchanges for a given pair
// Returns map: {exchange -> PriceData}
func (r *RedisAdapter) GetAllLatestPrices(ctx context.Context, pair models.TradingPair) (map[models.Exchange]models.PriceData, error) {
	pattern := fmt.Sprintf("price:*:%s", pair)

	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get keys from redis: %w", err)
	}

	result := make(map[models.Exchange]models.PriceData)

	for _, key := range keys {
		data, err := r.client.Get(ctx, key).Result()
		if err != nil {
			continue
		}

		var price models.PriceData
		if err := json.Unmarshal([]byte(data), &price); err != nil {
			continue
		}

		result[price.Exchange] = price
	}

	return result, nil
}

// SetMarketStats stores calculated market statistics
// Key format: "stats:{pair}"
func (r *RedisAdapter) SetMarketStats(ctx context.Context, pair models.TradingPair, stats models.MarketStats, ttl time.Duration) error {
	key := fmt.Sprintf("stats:%s", pair)

	data, err := json.Marshal(stats)
	if err != nil {
		return fmt.Errorf("failed to marshal market stats: %w", err)
	}

	if err := r.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set stats in redis: %w", err)
	}

	return nil
}

// GetMarketStats retrieves cached market statistics
func (r *RedisAdapter) GetMarketStats(ctx context.Context, pair models.TradingPair) (*models.MarketStats, error) {
	key := fmt.Sprintf("stats:%s", pair)

	data, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get stats from redis: %w", err)
	}

	var stats models.MarketStats
	if err := json.Unmarshal([]byte(data), &stats); err != nil {
		return nil, fmt.Errorf("failed to unmarshal market stats: %w", err)
	}

	return &stats, nil
}

// Ping verifies Redis connection is alive
func (r *RedisAdapter) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// Close closes the Redis connection
func (r *RedisAdapter) Close() error {
	return r.client.Close()
}
