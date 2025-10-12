package services

import (
	"context"
	"log/slog"
	"time"

	"marketflow/internal/ports/outbound"
)

// ComponentStatus represents the status of a system component
type ComponentStatus struct {
	Name      string                 `json:"name"`
	Status    string                 `json:"status"`
	LastCheck time.Time              `json:"last_check"`
	Error     string                 `json:"error,omitempty"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// SystemHealth represents the overall system health
type SystemHealth struct {
	Status     string            `json:"status"`
	Timestamp  time.Time         `json:"timestamp"`
	Components []ComponentStatus `json:"components"`
	Uptime     time.Duration     `json:"uptime"`
}

// HealthChecker handles system health checks
type HealthChecker struct {
	logger       *slog.Logger
	cacheRepo    outbound.CacheRepository
	storageRepo  outbound.StorageRepository
	startTime    time.Time
	checkTimeout time.Duration
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(logger *slog.Logger, cacheRepo outbound.CacheRepository, storageRepo outbound.StorageRepository) *HealthChecker {
	return &HealthChecker{
		logger:       logger,
		cacheRepo:    cacheRepo,
		storageRepo:  storageRepo,
		startTime:    time.Now(),
		checkTimeout: 5 * time.Second,
	}
}

// CheckHealth performs comprehensive health check
func (hc *HealthChecker) CheckHealth(ctx context.Context) *SystemHealth {
	checkTime := time.Now()

	hc.logger.Info("Performing health check")

	components := []ComponentStatus{
		hc.checkRedis(ctx),
		hc.checkPostgreSQL(ctx),
	}

	overallStatus := "healthy"
	for _, component := range components {
		if component.Status == "unhealthy" {
			overallStatus = "unhealthy"
			break
		}
	}

	health := &SystemHealth{
		Status:     overallStatus,
		Timestamp:  checkTime,
		Components: components,
		Uptime:     time.Since(hc.startTime),
	}

	hc.logger.Info("Health check completed", "status", overallStatus)

	return health
}

// checkRedis checks Redis connectivity
func (hc *HealthChecker) checkRedis(ctx context.Context) ComponentStatus {
	start := time.Now()

	checkCtx, cancel := context.WithTimeout(ctx, hc.checkTimeout)
	defer cancel()

	component := ComponentStatus{
		Name:      "redis",
		LastCheck: start,
		Details:   make(map[string]interface{}),
	}

	_, err := hc.cacheRepo.GetLatestPrice(checkCtx, "Exchange1", "BTCUSDT")

	duration := time.Since(start)
	component.Details["response_time_ms"] = duration.Milliseconds()

	if err != nil {
		component.Status = "unhealthy"
		component.Error = err.Error()
		hc.logger.Warn("Redis ping failed", "error", err)
	} else {
		component.Status = "healthy"
		hc.logger.Info("Redis ping successful")
	}

	return component
}

// checkPostgreSQL checks PostgreSQL connectivity
func (hc *HealthChecker) checkPostgreSQL(ctx context.Context) ComponentStatus {
	start := time.Now()

	checkCtx, cancel := context.WithTimeout(ctx, hc.checkTimeout)
	defer cancel()

	component := ComponentStatus{
		Name:      "postgresql",
		LastCheck: start,
		Details:   make(map[string]interface{}),
	}

	err := hc.storageRepo.Ping(checkCtx)

	duration := time.Since(start)
	component.Details["response_time_ms"] = duration.Milliseconds()

	if err != nil {
		component.Status = "unhealthy"
		component.Error = err.Error()
		hc.logger.Warn("PostgreSQL ping failed", "error", err)
	} else {
		component.Status = "healthy"
		hc.logger.Info("PostgreSQL ping successful")
	}

	return component
}

// GetQuickHealth returns a simple health status
func (hc *HealthChecker) GetQuickHealth() map[string]interface{} {
	return map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"uptime":    time.Since(hc.startTime),
	}
}
