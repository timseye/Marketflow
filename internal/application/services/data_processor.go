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
	batchChan        chan models.PriceData
	batchSize        int
	batchInterval    time.Duration
	ctx              context.Context
	cancel           context.CancelFunc
	workerWG         sync.WaitGroup
	batchWG          sync.WaitGroup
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
		batchChan:        make(chan models.PriceData, 1000),
		batchSize:        100,
		batchInterval:    500 * time.Millisecond,
		ctx:              ctx,
		cancel:           cancel,
	}
}

// Start starts the data processor with all workers and aggregator
func (dp *DataProcessor) Start() {
	dp.logger.Info("Starting data processor with worker pools",
		"workers_per_source", dp.workersPerSource,
		"buffer_size", dp.bufferSize,
		"batch_size", dp.batchSize,
		"batch_interval", dp.batchInterval)

	// Start fan-out workers
	dp.startWorkerPool()
	// Start fan-in aggregator
	dp.startResultAggregator()
	// Start batch writer for persistent storage
	dp.startBatchWriter()

	dp.priceAggregator.Start()

	dp.logger.Info("Data processor started successfully")
}

// Stop stops data processor gracefully
func (dp *DataProcessor) Stop() {
	dp.logger.Info("Stopping data processor...")

	dp.cancel()
	close(dp.inputChan)
	dp.workerWG.Wait()
	close(dp.batchChan)
	dp.batchWG.Wait()
	close(dp.resultChan)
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
		dp.workerWG.Add(1)
		go dp.worker(i)
	}

	dp.logger.Info("Started worker pool", "total_workers", totalWorkers)
}

// worker processes individual price data points
func (dp *DataProcessor) worker(workerID int) {
	defer dp.workerWG.Done()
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

	// Persist raw tick for historical queries/analytics via batcher
	dp.enqueueForBatch(data)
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

func (dp *DataProcessor) enqueueForBatch(data models.PriceData) {
	select {
	case dp.batchChan <- data:
	case <-dp.ctx.Done():
		return
	default:
		dp.logger.Warn("Batch channel is full, persisting synchronously", "symbol", data.Symbol, "exchange", data.Exchange)
		persistCtx := context.WithoutCancel(dp.ctx)
		if err := dp.storageRepo.SavePriceData(persistCtx, data); err != nil {
			dp.logger.Error("Failed to persist price data synchronously", "error", err, "symbol", data.Symbol, "exchange", data.Exchange)
		}
	}
}

func (dp *DataProcessor) startBatchWriter() {
	dp.batchWG.Add(1)
	go dp.batchWriter()
}

func (dp *DataProcessor) batchWriter() {
	defer dp.batchWG.Done()

	ticker := time.NewTicker(dp.batchInterval)
	defer ticker.Stop()

	batch := make([]models.PriceData, 0, dp.batchSize)
	persistCtx := context.WithoutCancel(dp.ctx)
	flush := func() {
		if len(batch) == 0 {
			return
		}

		if len(batch) == 1 {
			if err := dp.storageRepo.SavePriceData(persistCtx, batch[0]); err != nil {
				dp.logger.Error("Failed to persist single price data", "error", err, "symbol", batch[0].Symbol, "exchange", batch[0].Exchange)
			}
			batch = batch[:0]
			return
		}

		if err := dp.storageRepo.SavePriceDataBatch(persistCtx, batch); err != nil {
			dp.logger.Error("Failed to persist price data batch", "error", err, "batch_size", len(batch))
			for _, item := range batch {
				if err := dp.storageRepo.SavePriceData(persistCtx, item); err != nil {
					dp.logger.Error("Failed to persist price data after batch error", "error", err, "symbol", item.Symbol, "exchange", item.Exchange)
				}
			}
		}

		batch = batch[:0]
	}

	for {
		select {
		case <-dp.ctx.Done():
			for {
				select {
				case item, ok := <-dp.batchChan:
					if !ok {
						flush()
						return
					}
					batch = append(batch, item)
				default:
					flush()
					return
				}
			}
		case item, ok := <-dp.batchChan:
			if !ok {
				flush()
				return
			}
			batch = append(batch, item)
			if len(batch) >= dp.batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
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
