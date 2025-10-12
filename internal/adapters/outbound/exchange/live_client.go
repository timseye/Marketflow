package exchange

import (
	"context"
	"log"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"
)

// LiveClient handles connections to real exchange servers
type LiveClient struct {
	adapter *ExchangeAdapter
}

var _ outbound.ExchangeListener = (*LiveClient)(nil)

// NewLiveClient creates a new live client
func NewLiveClient(pairs []models.TradingPair) *LiveClient {
	return &LiveClient{
		adapter: NewExchangeAdapter(pairs),
	}
}

// Start implements outbound.ExchangeListener
func (l *LiveClient) Start(ctx context.Context, out chan<- models.PriceData) error {
	log.Println("Starting live client connections to exchanges...")
	return l.adapter.Start(ctx, out)
}
