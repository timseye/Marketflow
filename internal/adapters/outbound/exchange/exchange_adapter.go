package exchange

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports/outbound"
)

// ExchangeConfig represents configuration for a single exchange
type ExchangeConfig struct {
	Name     string
	Address  string
	Exchange models.Exchange
}

// ExchangeAdapter manages connections to multiple exchanges with separate goroutines
type ExchangeAdapter struct {
	configs []ExchangeConfig
	pairs   []models.TradingPair
}

var _ outbound.ExchangeListener = (*ExchangeAdapter)(nil)

// NewExchangeAdapter creates a new unified exchange adapter
func NewExchangeAdapter(pairs []models.TradingPair) *ExchangeAdapter {
	configs := []ExchangeConfig{
		{
			Name:     "Exchange1",
			Address:  "exchange1:40101",
			Exchange: models.Exchange1,
		},
		{
			Name:     "Exchange2",
			Address:  "exchange2:40102",
			Exchange: models.Exchange2,
		},
		{
			Name:     "Exchange3",
			Address:  "exchange3:40103",
			Exchange: models.Exchange3,
		},
	}

	return &ExchangeAdapter{
		configs: configs,
		pairs:   pairs,
	}
}

type exchangeMessage struct {
	Symbol    string  `json:"symbol"`    // "BTCUSDT"
	Price     float64 `json:"price"`     // 65432.10
	Timestamp int64   `json:"timestamp"` // Unix timestamp in milliseconds
}

// Start implements outbound.ExchangeListener - starts all exchange connections in separate goroutines
func (u *ExchangeAdapter) Start(ctx context.Context, out chan<- models.PriceData) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(u.configs))

	// Start a goroutine for each exchange
	for _, config := range u.configs {
		wg.Add(1)
		go func(cfg ExchangeConfig) {
			defer wg.Done()
			err := u.startExchangeConnection(ctx, cfg, out)
			if err != nil {
				select {
				case errChan <- fmt.Errorf("[%s] error: %w", cfg.Name, err):
				case <-ctx.Done():
				}
			}
		}(config)
	}

	// Wait for context cancellation or first error
	go func() {
		wg.Wait()
		close(errChan)
	}()

	// Return first error or context cancellation
	select {
	case err := <-errChan:
		if err != nil {
			return err
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// startExchangeConnection handles connection to a single exchange with reconnection logic
func (u *ExchangeAdapter) startExchangeConnection(ctx context.Context, config ExchangeConfig, out chan<- models.PriceData) error {
	for {
		// Check cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		log.Printf("[%s] Connecting to %s", config.Name, config.Address)
		conn, err := net.DialTimeout("tcp", config.Address, 10*time.Second)
		if err != nil {
			log.Printf("[%s] Connection failed: %v. Retrying in 5s...", config.Name, err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(5 * time.Second):
				continue
			}
		}

		log.Printf("[%s] Connected successfully", config.Name)

		// Read messages (blocks here until error)
		err = u.readMessages(ctx, conn, config, out)

		// Connection lost
		log.Printf("[%s] Connection lost: %v. Reconnecting...", config.Name, err)
		conn.Close()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
			// Continue to reconnect
		}
	}
}

// readMessages reads and processes incoming TCP messages from a specific connection
func (u *ExchangeAdapter) readMessages(ctx context.Context, conn net.Conn, config ExchangeConfig, out chan<- models.PriceData) error {
	scanner := bufio.NewScanner(conn)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Set read deadline (30 seconds timeout)
		conn.SetReadDeadline(time.Now().Add(30 * time.Second))

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("read error: %w", err)
			}
			return fmt.Errorf("connection closed")
		}

		line := scanner.Text()
		if line == "" {
			continue
		}

		// Parse and handle the message
		if err := u.handleMessage(ctx, []byte(line), config, out); err != nil {
			log.Printf("[%s] Failed to handle message: %v", config.Name, err)
			// Don't return error - continue processing other messages
		}
	}
}

// handleMessage parses JSON and sends data to channel
func (u *ExchangeAdapter) handleMessage(ctx context.Context, message []byte, config ExchangeConfig, out chan<- models.PriceData) error {
	// Parse JSON
	var trade exchangeMessage
	if err := json.Unmarshal(message, &trade); err != nil {
		return fmt.Errorf("failed to unmarshal: %w", err)
	}

	if !u.isWantedPair(trade.Symbol) {
		return nil
	}

	priceData, err := u.convertToPriceData(trade, config.Exchange)
	if err != nil {
		return fmt.Errorf("failed to convert: %w", err)
	}

	// Send data to channel while honoring caller context
	select {
	case out <- priceData:
	case <-ctx.Done():
		return ctx.Err()
	}

	return nil
}

// isWantedPair checks if we're interested in this trading pair
func (u *ExchangeAdapter) isWantedPair(symbol string) bool {
	for _, pair := range u.pairs {
		if string(pair) == symbol {
			return true
		}
	}
	return false
}

// convertToPriceData transforms exchange format to our domain model
func (u *ExchangeAdapter) convertToPriceData(trade exchangeMessage, exchange models.Exchange) (models.PriceData, error) {
	return models.PriceData{
		Exchange:  exchange,
		Symbol:    trade.Symbol,
		Price:     trade.Price,
		Volume:    0,
		Timestamp: trade.Timestamp, // Keep milliseconds for timestampFromMillis()
	}, nil
}
