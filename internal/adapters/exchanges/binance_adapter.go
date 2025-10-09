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

type BinanceAdapter struct {
	address string
	pairs   []models.TradingPair
	conn    net.Conn
}

var _ ports.ExchangeListener = (*BinanceAdapter)(nil)

func NewBinanceAdapter(pairs []models.TradingPair) *BinanceAdapter {
	return &BinanceAdapter{
		address: "127.0.0.1:40101",
		pairs:   pairs,
	}
}

type exchangeMessage struct {
	Symbol    string  `json:"symbol"`    // "BTCUSDT"
	Price     float64 `json:"price"`     // 65432.10
	Timestamp int64   `json:"timestamp"` // Unix timestamp in milliseconds
}

// Start implements ports.ExchangeListener
func (b *BinanceAdapter) Start(ctx context.Context, handler func(models.PriceData)) error {
	for {
		// Check cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		log.Printf("[Binance] Connecting to %s", b.address)
		conn, err := net.DialTimeout("tcp", b.address, 10*time.Second)
		if err != nil {
			log.Printf("[Binance] Connection failed: %v. Retrying in 5s...", err)
			time.Sleep(5 * time.Second)
			continue
		}
		b.conn = conn
		log.Println("[Binance] Connected successfully")

		// Read messages (blocks here until error)
		err = b.readMessages(ctx, handler)

		// Connection lost
		log.Printf("[Binance] Connection lost: %v. Reconnecting...", err)
		conn.Close()
		time.Sleep(5 * time.Second)
	}
}

// readMessages reads and processes incoming TCP messages
func (b *BinanceAdapter) readMessages(ctx context.Context, handler func(models.PriceData)) error {
	scanner := bufio.NewScanner(b.conn)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Set read deadline (30 seconds timeout)
		b.conn.SetReadDeadline(time.Now().Add(30 * time.Second))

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
		if err := b.handleMessage([]byte(line), handler); err != nil {
			log.Printf("[Binance] Failed to handle message: %v", err)
			// Don't return error - continue processing other messages
		}
	}
}

// handleMessage parses JSON and calls the handler
func (b *BinanceAdapter) handleMessage(message []byte, handler func(models.PriceData)) error {
	// Parse JSON
	var trade exchangeMessage
	if err := json.Unmarshal(message, &trade); err != nil {
		return fmt.Errorf("failed to unmarshal: %w", err)
	}

	if !b.isWantedPair(trade.Symbol) {
		return nil
	}

	priceData, err := b.convertToPriceData(trade)
	if err != nil {
		return fmt.Errorf("failed to convert: %w", err)
	}

	// Call the handler (this sends data to your application)
	handler(priceData)

	return nil
}

// isWantedPair checks if we're interested in this trading pair
func (b *BinanceAdapter) isWantedPair(symbol string) bool {
	for _, pair := range b.pairs {
		if string(pair) == symbol {
			return true
		}
	}
	return false
}

// convertToPriceData transforms exchange format to our domain model
func (b *BinanceAdapter) convertToPriceData(trade exchangeMessage) (models.PriceData, error) {
	// Build our domain model
	return models.PriceData{
		Exchange:  models.ExchangeBinance,
		Symbol:    trade.Symbol,
		Price:     trade.Price,
		Volume:    0,
		Timestamp: trade.Timestamp / 1000, // Convert milliseconds → seconds
	}, nil
}
