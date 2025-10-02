package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/domain/ports"

	"github.com/gorilla/websocket"
)

type BybitAdapter struct {
	url   string
	pairs []models.TradingPair
	conn  *websocket.Conn
}

var _ ports.ExchangeListener = (*BybitAdapter)(nil)

func NewBybitAdapter(pairs []models.TradingPair) *BybitAdapter {
	return &BybitAdapter{
		url:   "wss://stream.bybit.com/v5/public/spot", // Different URL!
		pairs: pairs,
	}
}

// Bybit subscription format is different!
type bybitSubscribeMessage struct {
	Op   string   `json:"op"`   // "subscribe" (not "SUBSCRIBE")
	Args []string `json:"args"` // ["publicTrade.BTCUSDT"]
}

// Bybit trade message format is VERY different from Binance!
type bybitTradeMessage struct {
	Topic string `json:"topic"` // "publicTrade.BTCUSDT"
	Type  string `json:"type"`  // "snapshot"
	Data  []struct {
		Symbol    string `json:"s"` // "BTCUSDT"
		Price     string `json:"p"` // "65432.10"
		Volume    string `json:"v"` // "0.123"
		Timestamp int64  `json:"T"` // Milliseconds
		Side      string `json:"S"` // "Buy" or "Sell"
	} `json:"data"`
}

// Start implements ports.ExchangeListener
func (b *BybitAdapter) Start(ctx context.Context, handler func(models.PriceData)) error {
	for {
		// Check cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Connect to WebSocket
		log.Printf("[Bybit] Connecting to %s", b.url)
		conn, _, err := websocket.DefaultDialer.DialContext(ctx, b.url, nil)
		if err != nil {
			log.Printf("[Bybit] Connection failed: %v. Retrying in 5s...", err)
			time.Sleep(5 * time.Second)
			continue
		}
		b.conn = conn
		log.Println("[Bybit] Connected successfully")

		// Subscribe to trading pairs
		if err := b.subscribe(); err != nil {
			log.Printf("[Bybit] Subscription failed: %v", err)
			conn.Close()
			time.Sleep(5 * time.Second)
			continue
		}

		// Read messages (blocks here until error)
		err = b.readMessages(ctx, handler)

		// Connection lost
		log.Printf("[Bybit] Connection lost: %v. Reconnecting...", err)
		conn.Close()
		time.Sleep(5 * time.Second)
	}
}

func (b *BybitAdapter) subscribe() error {
	// Bybit format: ["publicTrade.BTCUSDT", "publicTrade.ETHUSDT"]
	args := make([]string, len(b.pairs))
	for i, pair := range b.pairs {
		args[i] = "publicTrade." + string(pair)
	}

	msg := bybitSubscribeMessage{
		Op:   "subscribe", // Lowercase!
		Args: args,
	}

	log.Printf("[Bybit] Subscribing to: %v", args)
	if err := b.conn.WriteJSON(msg); err != nil {
		return fmt.Errorf("failed to send subscription: %w", err)
	}

	return nil
}

// readMessages reads and processes incoming WebSocket messages
func (b *BybitAdapter) readMessages(ctx context.Context, handler func(models.PriceData)) error {
	for {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Set read deadline (30 seconds timeout)
		b.conn.SetReadDeadline(time.Now().Add(30 * time.Second))

		// Read message (blocks here until message arrives)
		_, message, err := b.conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read error: %w", err)
		}

		// Parse and handle the message
		if err := b.handleMessage(message, handler); err != nil {
			log.Printf("[Bybit] Failed to handle message: %v", err)
			// Don't return error - continue processing other messages
		}
	}
}

// handleMessage parses JSON and calls the handler
func (b *BybitAdapter) handleMessage(message []byte, handler func(models.PriceData)) error {
	// Parse JSON
	var trade bybitTradeMessage
	if err := json.Unmarshal(message, &trade); err != nil {
		return fmt.Errorf("failed to unmarshal: %w", err)
	}

	// Bybit sends array of trades in "data" field
	if len(trade.Data) == 0 {
		return nil // Probably subscription confirmation
	}

	// Process each trade in the array
	for _, tradeData := range trade.Data {
		priceData, err := b.convertToPriceData(tradeData.Symbol, tradeData.Price, tradeData.Volume, tradeData.Timestamp)
		if err != nil {
			log.Printf("[Bybit] Convert error: %v", err)
			continue
		}
		handler(priceData)
	}

	return nil
}

func (b *BybitAdapter) convertToPriceData(symbol, priceStr, volumeStr string, timestamp int64) (models.PriceData, error) {
	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		return models.PriceData{}, fmt.Errorf("invalid price: %w", err)
	}

	volume, err := strconv.ParseFloat(volumeStr, 64)
	if err != nil {
		return models.PriceData{}, fmt.Errorf("invalid volume: %w", err)
	}

	return models.PriceData{
		Exchange:  models.ExchangeBybit, // Different exchange!
		Symbol:    symbol,
		Price:     price,
		Volume:    volume,
		Timestamp: timestamp / 1000, // Convert milliseconds → seconds
	}, nil
}
