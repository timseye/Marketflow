package inbound

import (
	"context"

	"marketflow/internal/application/services"
	"marketflow/internal/domain/models"
)

// interface for managing market data processing
type DataService interface {
	Start() error
	Stop()
	ProcessPriceData(data models.PriceData)
	GetStatus() map[string]interface{}
}

// interface for system health checks
type HealthService interface {
	CheckHealth(ctx context.Context) *services.SystemHealth
	GetQuickHealth() map[string]interface{}
}

// interface for switching between live/test modes
type ModeService interface {
	GetCurrentMode() services.OperationMode
	SwitchToTestMode() error
	SwitchToLiveMode() error
	StartTestGenerator() error
	GetStatus() map[string]interface{}
}

// interface for overall system distribution
type SystemService interface {
	Start() error
	Stop()
	GetCurrentMode() services.OperationMode
	SwitchToTestMode() error
	SwitchToLiveMode() error
	ProcessPriceData(data models.PriceData)
	GetStatus() map[string]interface{}
}

// interface for price aggregation and statistics
type PriceService interface {
	Start()
	Stop()
	AddPriceData(data models.PriceData)
}
