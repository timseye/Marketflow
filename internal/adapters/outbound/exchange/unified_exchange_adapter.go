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

// UnifiedExchangeAdapter manages connections to multiple exchanges with separate goroutines
type UnifiedExchangeAdapter struct {
	configs []ExchangeConfig
	pairs   []models.TradingPair
}

var _ outbound.ExchangeListener = (*UnifiedExchangeAdapter)(nil)

// NewUnifiedExchangeAdapter creates a new unified exchange adapter
func NewUnifiedExchangeAdapter(pairs []models.TradingPair) *UnifiedExchangeAdapter {
	configs := []ExchangeConfig{
		{
			Name:     "Exchange1",
			Address:  "127.0.0.1:40101",
			Exchange: models.Exchange1,
		},
		{
			Name:     "Exchange2",
			Address:  "127.0.0.1:40102",
			Exchange: models.Exchange2,
		},
		{
			Name:     "Exchange3",
			Address:  "127.0.0.1:40103",
			Exchange: models.Exchange3,
		},
	}

	return &UnifiedExchangeAdapter{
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
func (u *UnifiedExchangeAdapter) Start(ctx context.Context, handler func(models.PriceData)) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(u.configs))

	// Start a goroutine for each exchange
	for _, config := range u.configs {
		wg.Add(1)
		go func(cfg ExchangeConfig) {
			defer wg.Done()
			err := u.startExchangeConnection(ctx, cfg, handler)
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
func (u *UnifiedExchangeAdapter) startExchangeConnection(ctx context.Context, config ExchangeConfig, handler func(models.PriceData)) error {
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
		err = u.readMessages(ctx, conn, config, handler)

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
func (u *UnifiedExchangeAdapter) readMessages(ctx context.Context, conn net.Conn, config ExchangeConfig, handler func(models.PriceData)) error {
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
		if err := u.handleMessage([]byte(line), config, handler); err != nil {
			log.Printf("[%s] Failed to handle message: %v", config.Name, err)
			// Don't return error - continue processing other messages
		}
	}
}

// handleMessage parses JSON and calls the handler
func (u *UnifiedExchangeAdapter) handleMessage(message []byte, config ExchangeConfig, handler func(models.PriceData)) error {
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

	// Call the handler (this sends data to your application)
	handler(priceData)

	return nil
}

// isWantedPair checks if we're interested in this trading pair
func (u *UnifiedExchangeAdapter) isWantedPair(symbol string) bool {
	for _, pair := range u.pairs {
		if string(pair) == symbol {
			return true
		}
	}
	return false
}

// convertToPriceData transforms exchange format to our domain model
func (u *UnifiedExchangeAdapter) convertToPriceData(trade exchangeMessage, exchange models.Exchange) (models.PriceData, error) {
	return models.PriceData{
		Exchange:  exchange,
		Symbol:    trade.Symbol,
		Price:     trade.Price,
		Volume:    0,
		Timestamp: trade.Timestamp / 1000, // Convert milliseconds → seconds
	}, nil
}
