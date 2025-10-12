package services

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"marketflow/internal/adapters/outbound/exchange"
	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"
)

type OperationMode string

const (
	ModeTest OperationMode = "test"
	ModeLive OperationMode = "live"
)

// ModeManager handles switching between Live/Test modes
type ModeManager struct {
	logger           *slog.Logger
	dataProcessor    *DataProcessor
	mutex            sync.RWMutex
	currentMode      OperationMode
	currentListeners []outbound.ExchangeListener
	testGenerator    *exchange.TestGenerator
	ctx              context.Context
	cancel           context.CancelFunc
	tradingPairs     []models.TradingPair
}

// NewModeManager creates a new mode manager
func NewModeManager(logger *slog.Logger, dataProcessor *DataProcessor, tradingPairs []models.TradingPair) *ModeManager {
	ctx, cancel := context.WithCancel(context.Background())

	return &ModeManager{
		logger:        logger,
		dataProcessor: dataProcessor,
		currentMode:   ModeTest,
		ctx:           ctx,
		cancel:        cancel,
		tradingPairs:  tradingPairs,
	}
}

// GetCurrentMode returns the current operation mode
func (mm *ModeManager) GetCurrentMode() OperationMode {
	mm.mutex.RLock()
	defer mm.mutex.RUnlock()
	return mm.currentMode
}

// SwitchToTestMode switches to test mode with simulated data
func (mm *ModeManager) SwitchToTestMode() error {
	mm.mutex.Lock()
	defer mm.mutex.Unlock()

	// If already in test mode but no listeners are active, force restart
	if mm.currentMode == ModeTest && len(mm.currentListeners) > 0 {
		return fmt.Errorf("already in test mode with active listeners")
	}

	mm.logger.Info("Switching to test mode")

	if err := mm.stopCurrentListeners(); err != nil {
		return fmt.Errorf("failed to stop current listeners: %w", err)
	}

	mm.currentListeners = exchange.CreateTestModeAdapters(mm.tradingPairs)

	if err := mm.startListeners(); err != nil {
		return fmt.Errorf("failed to start test listeners: %w", err)
	}

	mm.currentMode = ModeTest
	mm.logger.Info("Successfully switched to test mode",
		"active_listeners", len(mm.currentListeners))

	return nil
}

// SwitchToLiveMode switches to live mode with real exchange data
func (mm *ModeManager) SwitchToLiveMode() error {
	mm.mutex.Lock()
	defer mm.mutex.Unlock()

	if mm.currentMode == ModeLive {
		return fmt.Errorf("already in live mode")
	}

	mm.logger.Info("Switching to live mode")

	if err := mm.stopCurrentListeners(); err != nil {
		return fmt.Errorf("failed to stop current listeners: %w", err)
	}

	if mm.testGenerator != nil {
		mm.logger.Info("Stopping test generator")
	}

	liveAdapter := exchange.CreateLiveAdapter(mm.tradingPairs)
	mm.currentListeners = []outbound.ExchangeListener{liveAdapter}

	if err := mm.startListeners(); err != nil {
		return fmt.Errorf("failed to start live listener: %w", err)
	}

	mm.currentMode = ModeLive
	mm.logger.Info("Successfully switched to live mode")

	return nil
}

// StartTestGenerator starts the test TCP server generator
func (mm *ModeManager) StartTestGenerator() error {
	mm.mutex.Lock()
	defer mm.mutex.Unlock()

	if mm.testGenerator != nil {
		return fmt.Errorf("test generator already running")
	}

	mm.logger.Info("Starting test generator")
	mm.testGenerator = exchange.CreateTestGenerator(mm.tradingPairs)

	go func() {
		if err := mm.testGenerator.StartTestServers(mm.ctx); err != nil {
			mm.logger.Error("Test generator error", "error", err)
		}
	}()

	mm.logger.Info("Test generator started on ports 40101, 40102, 40103")
	return nil
}

// Stop stops the mode manager and all listeners
func (mm *ModeManager) Stop() {
	mm.mutex.Lock()
	defer mm.mutex.Unlock()

	mm.logger.Info("Stopping mode manager")

	mm.cancel()
	if err := mm.stopCurrentListeners(); err != nil {
		mm.logger.Error("Error stopping listeners", "error", err)
	}

	mm.logger.Info("Mode manager stopped")
}

// startListeners starts all current listeners
func (mm *ModeManager) startListeners() error {
	if len(mm.currentListeners) == 0 {
		return fmt.Errorf("no listeners to start")
	}

	inputChan := mm.dataProcessor.GetInputChannel()

	for i, listener := range mm.currentListeners {
		go func(idx int, l outbound.ExchangeListener) {
			mm.logger.Info("Starting exchange listener", "listener_id", idx)

			if err := l.Start(mm.ctx, inputChan); err != nil {
				mm.logger.Error("Exchange listener error", "listener_id", idx, "error", err)
			}
		}(i, listener)
	}

	return nil
}

// stopCurrentListeners stops all current listeners
func (mm *ModeManager) stopCurrentListeners() error {
	if len(mm.currentListeners) == 0 {
		mm.logger.Info("No listeners to stop")
		return nil
	}

	mm.logger.Info("Stopping current listeners", "count", len(mm.currentListeners))

	mm.cancel()
	mm.ctx, mm.cancel = context.WithCancel(context.Background())
	mm.currentListeners = nil
	mm.testGenerator = nil

	mm.logger.Info("All listeners stopped")
	return nil
}

// GetStatus returns the current status of the mode manager
func (mm *ModeManager) GetStatus() map[string]interface{} {
	mm.mutex.RLock()
	defer mm.mutex.RUnlock()

	status := map[string]interface{}{
		"current_mode":     string(mm.currentMode),
		"active_listeners": len(mm.currentListeners),
		"trading_pairs":    mm.tradingPairs,
	}

	if mm.testGenerator != nil {
		status["test_generator"] = "running"
	} else {
		status["test_generator"] = "stopped"
	}

	return status
}
