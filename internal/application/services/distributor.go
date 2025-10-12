package services

import (
	"context"
	"log/slog"
	"sync"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"
)

// Distributor coordinates all services and implements the main business logic
type Distributor struct {
	logger          *slog.Logger
	dataProcessor   *DataProcessor
	priceAggregator *PriceAggregator
	modeManager     *ModeManager
	healthChecker   *HealthChecker
	marketService   *MarketService
	cacheRepo       outbound.CacheRepository
	storageRepo     outbound.StorageRepository
	tradingPairs    []models.TradingPair
	ctx             context.Context
	cancel          context.CancelFunc
	started         bool
	mutex           sync.RWMutex
}

// NewDistributor creates a new distributor with all services
func NewDistributor(logger *slog.Logger, cacheRepo outbound.CacheRepository, storageRepo outbound.StorageRepository, tradingPairs []models.TradingPair) *Distributor {
	ctx, cancel := context.WithCancel(context.Background())

	priceAggregator := NewPriceAggregator(logger.With("component", "price_aggregator"), storageRepo)
	dataProcessor := NewDataProcessor(logger.With("component", "data_processor"), cacheRepo, storageRepo, priceAggregator)
	marketService := NewMarketService(cacheRepo, storageRepo)

	modeManager := NewModeManager(
		logger.With("component", "mode_manager"),
		dataProcessor,
		tradingPairs,
	)

	healthChecker := NewHealthChecker(
		logger.With("component", "health_checker"),
		cacheRepo,
		storageRepo,
	)

	return &Distributor{
		logger:          logger,
		dataProcessor:   dataProcessor,
		priceAggregator: priceAggregator,
		modeManager:     modeManager,
		healthChecker:   healthChecker,
		marketService:   marketService,
		cacheRepo:       cacheRepo,
		storageRepo:     storageRepo,
		tradingPairs:    tradingPairs,
		ctx:             ctx,
		cancel:          cancel,
	}
}

// Start starts all services in the correct order
func (d *Distributor) Start() error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if d.started {
		return nil
	}

	d.logger.Info("Starting market data distributor", "trading_pairs", len(d.tradingPairs))
	d.dataProcessor.Start()

	// Always ensure test mode is properly initialized with listeners
	if err := d.modeManager.SwitchToTestMode(); err != nil {
		d.logger.Error("Failed to start in test mode", "error", err)
		return err
	}

	if err := d.modeManager.StartTestGenerator(); err != nil {
		d.logger.Warn("Failed to start test generator", "error", err)
	}

	d.started = true
	d.logger.Info("Market data distributor started successfully")

	return nil
}

// Stop stops all services gracefully
func (d *Distributor) Stop() {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if !d.started {
		return
	}

	d.logger.Info("Stopping market data distributor")

	d.modeManager.Stop()
	d.dataProcessor.Stop()

	d.cancel()

	d.started = false
	d.logger.Info("Market data distributor stopped")
}

// SwitchToTestMode switches the system to test mode
func (d *Distributor) SwitchToTestMode() error {
	d.logger.Info("Switching distributor to test mode")

	if err := d.modeManager.SwitchToTestMode(); err != nil {
		return err
	}

	if err := d.modeManager.StartTestGenerator(); err != nil {
		d.logger.Warn("Test generator already running or failed to start", "error", err)
	}

	d.logger.Info("Distributor switched to test mode successfully")
	return nil
}

// SwitchToLiveMode switches the system to live mode
func (d *Distributor) SwitchToLiveMode() error {
	d.logger.Info("Switching distributor to live mode")

	return d.modeManager.SwitchToLiveMode()
}

// GetCurrentMode returns the current operation mode
func (d *Distributor) GetCurrentMode() OperationMode {
	return d.modeManager.GetCurrentMode()
}

// GetHealthChecker returns the health checker
func (d *Distributor) GetHealthChecker() *HealthChecker {
	return d.healthChecker
}

// GetModeManager returns the mode manager
func (d *Distributor) GetModeManager() *ModeManager {
	return d.modeManager
}

// GetMarketService returns the market read/query service
func (d *Distributor) GetMarketService() *MarketService {
	return d.marketService
}

// GetStatus returns the current system status
func (d *Distributor) GetStatus() map[string]interface{} {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	status := map[string]interface{}{
		"started":       d.started,
		"trading_pairs": d.tradingPairs,
	}

	modeStatus := d.modeManager.GetStatus()
	status["mode"] = modeStatus

	return status
}

// ProcessPriceData method to send price data to the processor
func (d *Distributor) ProcessPriceData(data models.PriceData) {
	d.dataProcessor.ProcessData(data)
}
