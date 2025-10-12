package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"
)

// MarketService exposes read-oriented operations for price data.
type MarketService struct {
	cacheRepo   outbound.CacheRepository
	storageRepo outbound.StorageRepository
}

// PriceSummary captures basic statistics for a symbol within a time window.
type PriceSummary struct {
	Highest float64
	Lowest  float64
	Average float64
	Count   int
}

// NewMarketService wires a new MarketService instance.
func NewMarketService(cacheRepo outbound.CacheRepository, storageRepo outbound.StorageRepository) *MarketService {
	return &MarketService{
		cacheRepo:   cacheRepo,
		storageRepo: storageRepo,
	}
}

// GetLatestPrice returns the most recent price for a symbol across all exchanges.
// It prefers cache data and falls back to PostgreSQL when cache is empty.
func (ms *MarketService) GetLatestPrice(ctx context.Context, symbol string) (models.PriceData, error) {
	pair := models.TradingPair(symbol)
	if !pair.IsValid() {
		return models.PriceData{}, fmt.Errorf("unknown trading pair: %s", symbol)
	}

	prices, err := ms.cacheRepo.GetAllLatestPrices(ctx, pair)
	if err == nil && len(prices) > 0 {
		return pickNewest(prices), nil
	}

	// Fallback to storage when cache misses or errors.
	dbPrices, dbErr := ms.storageRepo.GetLatestPrices(ctx, pair)
	if dbErr != nil {
		return models.PriceData{}, fmt.Errorf("unable to load latest price: cache_err=%v storage_err=%w", err, dbErr)
	}
	if len(dbPrices) == 0 {
		return models.PriceData{}, fmt.Errorf("no price data found for pair %s", symbol)
	}

	if err == nil {
		// Populate cache for future hits (best-effort).
		for _, price := range dbPrices {
			_ = ms.cacheRepo.SetLatestPrice(ctx, price.Exchange, pair, price)
		}
	}

	return pickNewest(dbPrices), nil
}

// GetLatestPriceByExchange returns the most recent price for a symbol from a specific exchange.
func (ms *MarketService) GetLatestPriceByExchange(ctx context.Context, symbol string, exchange models.Exchange) (models.PriceData, error) {
	if !exchange.IsValid() {
		return models.PriceData{}, fmt.Errorf("unknown exchange: %s", exchange)
	}

	pair := models.TradingPair(symbol)
	if !pair.IsValid() {
		return models.PriceData{}, fmt.Errorf("unknown trading pair: %s", symbol)
	}

	price, err := ms.cacheRepo.GetLatestPrice(ctx, exchange, pair)
	if err == nil && price != nil {
		return *price, nil
	}

	// Fallback to storage when cache is empty or unavailable.
	prices, dbErr := ms.storageRepo.GetLatestPrices(ctx, pair)
	if dbErr != nil {
		return models.PriceData{}, fmt.Errorf("unable to load latest price: cache_err=%v storage_err=%w", err, dbErr)
	}

	priceData, ok := prices[exchange]
	if !ok {
		return models.PriceData{}, fmt.Errorf("no price data found for %s on %s", symbol, exchange)
	}

	if err == nil {
		_ = ms.cacheRepo.SetLatestPrice(ctx, exchange, pair, priceData)
	}

	return priceData, nil
}

// GetPriceSummary returns aggregated statistics for a symbol over the requested period.
// If exchangeFilter is nil, all exchanges are considered.
func (ms *MarketService) GetPriceSummary(ctx context.Context, symbol string, period time.Duration, exchangeFilter *models.Exchange) (PriceSummary, error) {
	if period <= 0 {
		period = time.Minute
	}

	pair := models.TradingPair(symbol)
	if !pair.IsValid() {
		return PriceSummary{}, fmt.Errorf("unknown trading pair: %s", symbol)
	}

	if exchangeFilter != nil && !exchangeFilter.IsValid() {
		return PriceSummary{}, fmt.Errorf("unknown exchange: %s", *exchangeFilter)
	}

	to := time.Now().UTC()
	from := to.Add(-period)

	history, err := ms.storageRepo.GetPriceHistory(ctx, pair, from, to)
	if err != nil {
		return PriceSummary{}, fmt.Errorf("failed to load price history: %w", err)
	}

	summary, err := computeSummary(history, exchangeFilter)
	if err != nil {
		return PriceSummary{}, err
	}

	return summary, nil
}

// GetHighestPrice returns the max price for a symbol across all exchanges during the period.
func (ms *MarketService) GetHighestPrice(ctx context.Context, symbol string, period time.Duration) (float64, error) {
	summary, err := ms.GetPriceSummary(ctx, symbol, period, nil)
	if err != nil {
		return 0, err
	}
	return summary.Highest, nil
}

// GetHighestPriceByExchange returns the max price for a symbol from a specific exchange.
func (ms *MarketService) GetHighestPriceByExchange(ctx context.Context, symbol string, exchange models.Exchange, period time.Duration) (float64, error) {
	summary, err := ms.GetPriceSummary(ctx, symbol, period, &exchange)
	if err != nil {
		return 0, err
	}
	return summary.Highest, nil
}

// GetLowestPrice returns the minimum price for a symbol across all exchanges during the period.
func (ms *MarketService) GetLowestPrice(ctx context.Context, symbol string, period time.Duration) (float64, error) {
	summary, err := ms.GetPriceSummary(ctx, symbol, period, nil)
	if err != nil {
		return 0, err
	}
	return summary.Lowest, nil
}

// GetLowestPriceByExchange returns the minimum price for a symbol from a specific exchange during the period.
func (ms *MarketService) GetLowestPriceByExchange(ctx context.Context, symbol string, exchange models.Exchange, period time.Duration) (float64, error) {
	summary, err := ms.GetPriceSummary(ctx, symbol, period, &exchange)
	if err != nil {
		return 0, err
	}
	return summary.Lowest, nil
}

// GetAveragePrice returns the average price for a symbol across all exchanges during the period.
func (ms *MarketService) GetAveragePrice(ctx context.Context, symbol string, period time.Duration) (float64, error) {
	summary, err := ms.GetPriceSummary(ctx, symbol, period, nil)
	if err != nil {
		return 0, err
	}
	return summary.Average, nil
}

// GetAveragePriceByExchange returns the average price for a symbol from a specific exchange during the period.
func (ms *MarketService) GetAveragePriceByExchange(ctx context.Context, symbol string, exchange models.Exchange, period time.Duration) (float64, error) {
	summary, err := ms.GetPriceSummary(ctx, symbol, period, &exchange)
	if err != nil {
		return 0, err
	}
	return summary.Average, nil
}

// pickNewest selects the latest price datapoint by timestamp.
func pickNewest(prices map[models.Exchange]models.PriceData) models.PriceData {
	var (
		newest models.PriceData
		found  bool
	)

	for _, price := range prices {
		if !found || price.Timestamp > newest.Timestamp {
			newest = price
			found = true
		}
	}

	return newest
}

func computeSummary(history []models.PriceData, exchangeFilter *models.Exchange) (PriceSummary, error) {
	var (
		sum     float64
		count   int
		highest float64
		lowest  float64
	)

	for _, price := range history {
		if exchangeFilter != nil && price.Exchange != *exchangeFilter {
			continue
		}

		if count == 0 {
			highest = price.Price
			lowest = price.Price
		} else {
			if price.Price > highest {
				highest = price.Price
			}
			if price.Price < lowest {
				lowest = price.Price
			}
		}

		sum += price.Price
		count++
	}

	if count == 0 {
		return PriceSummary{}, errors.New("no price data available for requested parameters")
	}

	return PriceSummary{
		Highest: highest,
		Lowest:  lowest,
		Average: sum / float64(count),
		Count:   count,
	}, nil
}
