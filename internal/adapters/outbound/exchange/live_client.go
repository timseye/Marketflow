package exchange

import (
	"context"
	"log"

	"marketflow/internal/domain/models"
)

// LiveClient handles connections to real exchange servers
type LiveClient struct {
	adapter *ExchangeAdapter
}

// NewLiveClient creates a new live client
func NewLiveClient(pairs []models.TradingPair) *LiveClient {
	return &LiveClient{
		adapter: NewExchangeAdapter(pairs),
	}
}

// Start implements outbound.ExchangeListener
func (l *LiveClient) Start(ctx context.Context, handler func(models.PriceData)) error {
	log.Println("Starting live client connections to exchanges...")
	return l.adapter.Start(ctx, handler)
}
