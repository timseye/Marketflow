package exchanges

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/ports"
)

type CoinbaseAdapter struct {
	address string
	pairs   []models.TradingPair
	conn    net.Conn
}

var _ ports.ExchangeListener = (*CoinbaseAdapter)(nil)

func NewCoinbaseAdapter(pairs []models.TradingPair) *CoinbaseAdapter {
	return &CoinbaseAdapter{
		address: "127.0.0.1:40103",
		pairs:   pairs,
	}
}

// Start implements ports.ExchangeListener
func (c *CoinbaseAdapter) Start(ctx context.Context, handler func(models.PriceData)) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		log.Printf("[Coinbase] Connecting to %s", c.address)
		conn, err := net.DialTimeout("tcp", c.address, 10*time.Second)
		if err != nil {
			log.Printf("[Coinbase] Connection failed: %v. Retrying in 5s...", err)
			time.Sleep(5 * time.Second)
			continue
		}
		c.conn = conn
		log.Println("[Coinbase] Connected successfully")

		err = c.readMessages(ctx, handler)

		log.Printf("[Coinbase] Connection lost: %v. Reconnecting...", err)
		conn.Close()
		time.Sleep(5 * time.Second)
	}
}

// readMessages reads and processes incoming TCP messages
func (c *CoinbaseAdapter) readMessages(ctx context.Context, handler func(models.PriceData)) error {
	scanner := bufio.NewScanner(c.conn)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		c.conn.SetReadDeadline(time.Now().Add(30 * time.Second))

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

		if err := c.handleMessage([]byte(line), handler); err != nil {
			log.Printf("[Coinbase] Failed to handle message: %v", err)
		}
	}
}

// handleMessage parses JSON and calls the handler
func (c *CoinbaseAdapter) handleMessage(message []byte, handler func(models.PriceData)) error {
	var trade exchangeMessage
	if err := json.Unmarshal(message, &trade); err != nil {
		return fmt.Errorf("failed to unmarshal: %w", err)
	}

	if !c.isWantedPair(trade.Symbol) {
		return nil
	}

	priceData, err := c.convertToPriceData(trade)
	if err != nil {
		return fmt.Errorf("failed to convert: %w", err)
	}

	handler(priceData)
	return nil
}

// isWantedPair checks if we're interested in this trading pair
func (c *CoinbaseAdapter) isWantedPair(symbol string) bool {
	for _, pair := range c.pairs {
		if string(pair) == symbol {
			return true
		}
	}
	return false
}

// convertToPriceData transforms exchange format to our domain model
func (c *CoinbaseAdapter) convertToPriceData(trade exchangeMessage) (models.PriceData, error) {
	return models.PriceData{
		Exchange:  models.ExchangeCoinbase,
		Symbol:    trade.Symbol,
		Price:     trade.Price,
		Volume:    0,
		Timestamp: trade.Timestamp / 1000,
	}, nil
}
