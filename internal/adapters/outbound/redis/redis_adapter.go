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
// TTL: 10 seconds
func (r *RedisAdapter) SetLatestPrice(ctx context.Context, exchange models.Exchange, pair models.TradingPair, price models.PriceData) error {
	key := fmt.Sprintf("price:%s:%s", exchange, pair)

	// Serialize to JSON
	data, err := json.Marshal(price)
	if err != nil {
		return fmt.Errorf("failed to marshal price data: %w", err)
	}

	// Store with 10 second TTL
	if err := r.client.Set(ctx, key, data, 10*time.Second).Err(); err != nil {
		return fmt.Errorf("failed to set price in redis: %w", err)
	}

	return nil
}

// GetLatestPrice retrieves the latest price for a specific exchange and pair
func (r *RedisAdapter) GetLatestPrice(ctx context.Context, exchange models.Exchange, pair models.TradingPair) (*models.PriceData, error) {
	key := fmt.Sprintf("price:%s:%s", exchange, pair)

	// Get from Redis
	data, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil // Not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get price from redis: %w", err)
	}

	// Deserialize
	var price models.PriceData
	if err := json.Unmarshal([]byte(data), &price); err != nil {
		return nil, fmt.Errorf("failed to unmarshal price data: %w", err)
	}

	return &price, nil
}

// GetAllLatestPrices retrieves latest prices from all exchanges for a given pair
// Returns map: {exchange -> PriceData}
func (r *RedisAdapter) GetAllLatestPrices(ctx context.Context, pair models.TradingPair) (map[models.Exchange]models.PriceData, error) {
	// Pattern: "price:*:{pair}"
	pattern := fmt.Sprintf("price:*:%s", pair)

	// Find all matching keys
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get keys from redis: %w", err)
	}

	result := make(map[models.Exchange]models.PriceData)

	// Get each price
	for _, key := range keys {
		data, err := r.client.Get(ctx, key).Result()
		if err != nil {
			continue // Skip if expired or error
		}

		var price models.PriceData
		if err := json.Unmarshal([]byte(data), &price); err != nil {
			continue // Skip if unmarshal fails
		}

		result[price.Exchange] = price
	}

	return result, nil
}

// SetMarketStats stores calculated market statistics
// Key format: "stats:{pair}"
func (r *RedisAdapter) SetMarketStats(ctx context.Context, pair models.TradingPair, stats models.MarketStats, ttl time.Duration) error {
	key := fmt.Sprintf("stats:%s", pair)

	// Serialize to JSON
	data, err := json.Marshal(stats)
	if err != nil {
		return fmt.Errorf("failed to marshal market stats: %w", err)
	}

	// Store with custom TTL
	if err := r.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set stats in redis: %w", err)
	}

	return nil
}

// GetMarketStats retrieves cached market statistics
func (r *RedisAdapter) GetMarketStats(ctx context.Context, pair models.TradingPair) (*models.MarketStats, error) {
	key := fmt.Sprintf("stats:%s", pair)

	// Get from Redis
	data, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil // Not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get stats from redis: %w", err)
	}

	// Deserialize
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
