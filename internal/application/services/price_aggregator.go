package services

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"
)

type PriceStats struct {
	Symbol      string
	Exchange    models.Exchange
	Count       int
	Sum         float64
	Min         float64
	Max         float64
	FirstUpdate time.Time
	LastUpdate  time.Time
}

func (ps *PriceStats) Average() float64 {
	if ps.Count == 0 {
		return 0
	}
	return ps.Sum / float64(ps.Count)
}

// PriceWindow represents a time window of price data
type PriceWindow struct {
	mutex sync.RWMutex
	data  map[string]map[models.Exchange]*PriceStats
}

// NewPriceWindow creates a new price window
func NewPriceWindow() *PriceWindow {
	return &PriceWindow{
		data: make(map[string]map[models.Exchange]*PriceStats),
	}
}

// AddPrice adds a price to the window
func (pw *PriceWindow) AddPrice(priceData models.PriceData) {
	pw.mutex.Lock()
	defer pw.mutex.Unlock()

	symbol := priceData.Symbol
	exchange := priceData.Exchange

	if pw.data[symbol] == nil {
		pw.data[symbol] = make(map[models.Exchange]*PriceStats)
	}

	if pw.data[symbol][exchange] == nil {
		pw.data[symbol][exchange] = &PriceStats{
			Symbol:      symbol,
			Exchange:    exchange,
			Min:         priceData.Price,
			Max:         priceData.Price,
			FirstUpdate: time.Now(),
		}
	}

	stats := pw.data[symbol][exchange]
	stats.Count++
	stats.Sum += priceData.Price
	stats.LastUpdate = time.Now()

	if priceData.Price < stats.Min {
		stats.Min = priceData.Price
	}
	if priceData.Price > stats.Max {
		stats.Max = priceData.Price
	}
}

// GetStats returns a copy of all statistics
func (pw *PriceWindow) GetStats() map[string]map[models.Exchange]*PriceStats {
	pw.mutex.RLock()
	defer pw.mutex.RUnlock()

	result := make(map[string]map[models.Exchange]*PriceStats)
	for symbol, exchanges := range pw.data {
		result[symbol] = make(map[models.Exchange]*PriceStats)
		for exchange, stats := range exchanges {
			statsCopy := *stats
			result[symbol][exchange] = &statsCopy
		}
	}
	return result
}

// clear all data in the window
func (pw *PriceWindow) Clear() {
	pw.mutex.Lock()
	defer pw.mutex.Unlock()

	pw.data = make(map[string]map[models.Exchange]*PriceStats)
}

// PriceAggregator handles price aggregation and min/max/avg calculations
type PriceAggregator struct {
	logger              *slog.Logger
	storageRepo         outbound.StorageRepository
	inputChan           chan models.PriceData
	currentWindow       *PriceWindow
	ctx                 context.Context
	cancel              context.CancelFunc
	wg                  sync.WaitGroup
	aggregationInterval time.Duration
	cleanupThreshold    time.Duration
}

// NewPriceAggregator creates a new price aggregator
func NewPriceAggregator(logger *slog.Logger, storageRepo outbound.StorageRepository) *PriceAggregator {
	ctx, cancel := context.WithCancel(context.Background())

	return &PriceAggregator{
		logger:              logger,
		storageRepo:         storageRepo,
		inputChan:           make(chan models.PriceData, 1000),
		currentWindow:       NewPriceWindow(),
		ctx:                 ctx,
		cancel:              cancel,
		aggregationInterval: 1 * time.Minute,
		cleanupThreshold:    2 * time.Minute,
	}
}

// Start starts the price aggregator
func (pa *PriceAggregator) Start() {
	pa.logger.Info("Starting price aggregator", "aggregation_interval", pa.aggregationInterval)

	pa.wg.Add(1)
	go pa.processData()

	pa.wg.Add(1)
	go pa.aggregationTicker()

	pa.logger.Info("Price aggregator started")
}

// Stop stops the price aggregator
func (pa *PriceAggregator) Stop() {
	pa.logger.Info("Stopping price aggregator...")

	pa.cancel()
	close(pa.inputChan)
	pa.wg.Wait()

	pa.logger.Info("Price aggregator stopped")
}

// AddPriceData adds price data to be aggregated
func (pa *PriceAggregator) AddPriceData(data models.PriceData) {
	select {
	case pa.inputChan <- data:
	case <-pa.ctx.Done():
		return
	default:
		pa.logger.Warn("Price aggregator input channel is full, dropping data", "symbol", data.Symbol, "exchange", data.Exchange)
	}
}

// processData processes incoming price data
func (pa *PriceAggregator) processData() {
	defer pa.wg.Done()

	pa.logger.Info("Price aggregator data processor started")

	for {
		select {
		case <-pa.ctx.Done():
			pa.logger.Info("Price aggregator data processor stopping")
			return

		case data, ok := <-pa.inputChan:
			if !ok {
				pa.logger.Info("Price aggregator input channel closed")
				return
			}

			pa.currentWindow.AddPrice(data)

			pa.logger.Info("Price data added to aggregation window",
				"symbol", data.Symbol,
				"exchange", data.Exchange,
				"price", data.Price)
		}
	}
}

// aggregationTicker handles periodic aggregation
func (pa *PriceAggregator) aggregationTicker() {
	defer pa.wg.Done()

	ticker := time.NewTicker(pa.aggregationInterval)
	defer ticker.Stop()

	pa.logger.Info("Price aggregator ticker started")

	for {
		select {
		case <-pa.ctx.Done():
			pa.logger.Info("Price aggregator ticker stopping")
			return

		case <-ticker.C:
			pa.performAggregation()
		}
	}
}

// performAggregation performs the actual aggregation and storage
func (pa *PriceAggregator) performAggregation() {
	pa.logger.Info("Performing price aggregation")

	windowStats := pa.currentWindow.GetStats()
	pa.currentWindow.Clear()

	totalProcessed := 0
	for symbol, exchanges := range windowStats {
		for exchange, stats := range exchanges {
			if stats.Count == 0 {
				continue
			}

			marketStats := models.MarketStats{
				PairName:     symbol,
				ExchangeID:   string(exchange),
				Timestamp:    time.Now(),
				AveragePrice: stats.Average(),
				MinPrice:     stats.Min,
				MaxPrice:     stats.Max,
			}

			if err := pa.storageRepo.SaveMarketStats(pa.ctx, marketStats); err != nil {
				pa.logger.Error("Failed to save market stats",
					"error", err,
					"symbol", symbol,
					"exchange", exchange)
				continue
			}

			totalProcessed++

			pa.logger.Info("Market stats saved",
				"symbol", symbol,
				"exchange", exchange,
				"count", stats.Count,
				"avg_price", stats.Average(),
				"min_price", stats.Min,
				"max_price", stats.Max)
		}
	}

	pa.logger.Info("Price aggregation completed", "total_processed", totalProcessed, "symbols", len(windowStats))

	pa.cleanupStalePriceData()
}

func (pa *PriceAggregator) cleanupStalePriceData() {
	cutoff := time.Now().Add(-pa.cleanupThreshold)

	deleted, err := pa.storageRepo.DeletePriceDataBefore(pa.ctx, cutoff)
	if err != nil {
		pa.logger.Error("Failed to cleanup old price data", "error", err, "cutoff", cutoff)
		return
	}

	if deleted > 0 {
		pa.logger.Info("Cleaned up stale price data", "rows_deleted", deleted, "cutoff", cutoff)
	}
}
