package services

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"
)

// WorkerResult result of processing by a worker
type WorkerResult struct {
	Data        models.PriceData
	ProcessedAt time.Time
	WorkerID    int
}

// DataProcessor handles data processing of worker pools and fan-in/fan-out patterns
type DataProcessor struct {
	logger           *slog.Logger
	cacheRepo        outbound.CacheRepository
	storageRepo      outbound.StorageRepository
	priceAggregator  *PriceAggregator
	workersPerSource int
	bufferSize       int
	inputChan        chan models.PriceData
	resultChan       chan WorkerResult
	ctx              context.Context
	cancel           context.CancelFunc
	wg               sync.WaitGroup
}

// NewDataProcessor creates a new data processor with worker pools
func NewDataProcessor(logger *slog.Logger, cacheRepo outbound.CacheRepository, storageRepo outbound.StorageRepository, priceAggregator *PriceAggregator) *DataProcessor {
	ctx, cancel := context.WithCancel(context.Background())

	return &DataProcessor{
		logger:           logger,
		cacheRepo:        cacheRepo,
		storageRepo:      storageRepo,
		priceAggregator:  priceAggregator,
		workersPerSource: 5,
		bufferSize:       1000,
		inputChan:        make(chan models.PriceData, 1000),
		resultChan:       make(chan WorkerResult, 1000),
		ctx:              ctx,
		cancel:           cancel,
	}
}

// Start starts the data processor with all workers and aggregator
func (dp *DataProcessor) Start() {
	dp.logger.Info("Starting data processor with worker pools",
		"workers_per_source", dp.workersPerSource,
		"buffer_size", dp.bufferSize)

	// Start fan-out workers
	dp.startWorkerPool()
	// Start fan-in aggregator
	dp.startResultAggregator()

	dp.priceAggregator.Start()

	dp.logger.Info("Data processor started successfully")
}

// Stop stops data processor gracefully
func (dp *DataProcessor) Stop() {
	dp.logger.Info("Stopping data processor...")

	dp.cancel()
	close(dp.inputChan)
	dp.wg.Wait()
	dp.priceAggregator.Stop()

	dp.logger.Info("Data processor stopped")
}

// ProcessData sends data to the worker pool
func (dp *DataProcessor) ProcessData(data models.PriceData) {
	select {
	case dp.inputChan <- data:
	case <-dp.ctx.Done():
		return
	default:
		dp.logger.Warn("Data processor channel is full, dropping data", "symbol", data.Symbol, "exchange", data.Exchange)
	}
}

// startWorkerPool creates and starts worker goroutines
func (dp *DataProcessor) startWorkerPool() {
	totalWorkers := dp.workersPerSource * 3

	for i := 0; i < totalWorkers; i++ {
		dp.wg.Add(1)
		go dp.worker(i)
	}

	dp.logger.Info("Started worker pool", "total_workers", totalWorkers)
}

// worker processes individual price data points
func (dp *DataProcessor) worker(workerID int) {
	defer dp.wg.Done()
	dp.logger.Info("Worker started", "worker_id", workerID)

	for {
		select {
		case <-dp.ctx.Done():
			dp.logger.Info("Worker stopping", "worker_id", workerID)
			return

		case data, ok := <-dp.inputChan:
			if !ok {
				dp.logger.Info("Worker input channel closed", "worker_id", workerID)
				return
			}
			dp.processItem(data, workerID)
		}
	}
}

// processItem handles the actual processing of a single price data item
func (dp *DataProcessor) processItem(data models.PriceData, workerID int) {
	start := time.Now()

	pair := models.TradingPair(data.Symbol)
	if err := dp.cacheRepo.SetLatestPrice(dp.ctx, data.Exchange, pair, data); err != nil {
		dp.logger.Error("Failed to cache price data", "error", err, "symbol", data.Symbol, "exchange", data.Exchange, "worker_id", workerID)
	}

	// Persist raw tick for historical queries/analytics
	if err := dp.storageRepo.SavePriceData(dp.ctx, data); err != nil {
		dp.logger.Error("Failed to persist price data", "error", err, "symbol", data.Symbol, "exchange", data.Exchange, "worker_id", workerID)
	}
	dp.priceAggregator.AddPriceData(data)

	result := WorkerResult{
		Data:        data,
		ProcessedAt: time.Now(),
		WorkerID:    workerID,
	}

	select {
	case dp.resultChan <- result:
	case <-dp.ctx.Done():
		return
	default:
		dp.logger.Warn("Result channel is full, dropping result", "worker_id", workerID, "symbol", data.Symbol)
	}

	processingTime := time.Since(start)
	dp.logger.Info("Data processed", "worker_id", workerID, "symbol", data.Symbol, "exchange", data.Exchange, "processing_time", processingTime)
}

// startResultAggregator starts fan-in
func (dp *DataProcessor) startResultAggregator() {
	dp.wg.Add(1)
	go dp.resultAggregator()
}

// resultAggregator collects results from all workers
func (dp *DataProcessor) resultAggregator() {
	defer dp.wg.Done()

	dp.logger.Info("Result aggregator started")

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	processedCount := 0
	workerStats := make(map[int]int)

	for {
		select {
		case <-dp.ctx.Done():
			dp.logger.Info("Result aggregator stopping", "total_processed", processedCount, "worker_stats", workerStats)
			return

		case result, ok := <-dp.resultChan:
			if !ok {
				dp.logger.Info("Result channel closed")
				return
			}

			processedCount++
			workerStats[result.WorkerID]++

		case <-ticker.C:
			dp.logProcessingStats(processedCount, workerStats)
		}
	}
}

// logProcessingStats logs processing statistics
func (dp *DataProcessor) logProcessingStats(totalProcessed int, workerStats map[int]int) {
	dp.logger.Info("Processing statistics",
		"total_processed", totalProcessed,
		"active_workers", len(workerStats),
		"avg_per_worker", totalProcessed/max(len(workerStats), 1))
}

// GetInputChannel returns the input channel for feeding data
func (dp *DataProcessor) GetInputChannel() chan<- models.PriceData {
	return dp.inputChan
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
