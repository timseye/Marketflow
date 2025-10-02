package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/domain/ports"

	"github.com/gorilla/websocket"
)

type BinanceAdapter struct {
	url   string
	pairs []models.TradingPair
	conn  *websocket.Conn
}

var _ ports.ExchangeListener = (*BinanceAdapter)(nil)

func NewBinanceAdapter(pairs []models.TradingPair) *BinanceAdapter {
	return &BinanceAdapter{
		url:   "wss://stream.binance.com:9443/ws",
		pairs: pairs,
	}
}

type binanceSubscribeMessage struct {
	Method string   `json:"method"`
	Params []string `json:"params"`
	ID     int      `json:"id"`
}

type binanceTradeMessage struct {
	EventType string `json:"e"` // "trade"
	EventTime int64  `json:"E"` // Event timestamp (milliseconds)
	Symbol    string `json:"s"` // "BTCUSDT"
	Price     string `json:"p"` // "65432.10" (string in Binance API!)
	Quantity  string `json:"q"` // "0.123" (volume)
	TradeTime int64  `json:"T"` // Trade timestamp (milliseconds)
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

		// Connect to WebSocket
		log.Printf("[Binance] Connecting to %s", b.url)
		conn, _, err := websocket.DefaultDialer.DialContext(ctx, b.url, nil)
		if err != nil {
			log.Printf("[Binance] Connection failed: %v. Retrying in 5s...", err)
			time.Sleep(5 * time.Second)
			continue
		}
		b.conn = conn
		log.Println("[Binance] Connected successfully")

		// Subscribe to trading pairs
		if err := b.subscribe(); err != nil {
			log.Printf("[Binance] Subscription failed: %v", err)
			conn.Close()
			time.Sleep(5 * time.Second)
			continue
		}

		// Read messages (blocks here until error)
		err = b.readMessages(ctx, handler)

		// Connection lost
		log.Printf("[Binance] Connection lost: %v. Reconnecting...", err)
		conn.Close()
		time.Sleep(5 * time.Second)
	}
}

func (b *BinanceAdapter) subscribe() error {
	params := make([]string, len(b.pairs))
	for i, pair := range b.pairs {
		params[i] = strings.ToLower(string(pair)) + "@trade"
	}

	msg := binanceSubscribeMessage{
		Method: "SUBSCRIBE",
		Params: params,
		ID:     1,
	}

	log.Printf("[Binance] Subscribing to: %v", params)
	if err := b.conn.WriteJSON(msg); err != nil {
		return fmt.Errorf("failed to send subscription: %w", err)
	}

	return nil
}

// readMessages reads and processes incoming WebSocket messages
func (b *BinanceAdapter) readMessages(ctx context.Context, handler func(models.PriceData)) error {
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
			log.Printf("[Binance] Failed to handle message: %v", err)
			// Don't return error - continue processing other messages
		}
	}
}

// handleMessage parses JSON and calls the handler
func (b *BinanceAdapter) handleMessage(message []byte, handler func(models.PriceData)) error {
	// Parse JSON
	var trade binanceTradeMessage
	if err := json.Unmarshal(message, &trade); err != nil {
		return fmt.Errorf("failed to unmarshal: %w", err)
	}

	// Skip non-trade messages (like subscription confirmations)
	if trade.EventType != "trade" {
		return nil
	}

	// Convert Binance data to our domain model
	priceData, err := b.convertToPriceData(trade)
	if err != nil {
		return fmt.Errorf("failed to convert: %w", err)
	}

	// Call the handler (this sends data to your application)
	handler(priceData)

	return nil
}

// convertToPriceData transforms Binance format to our domain model
func (b *BinanceAdapter) convertToPriceData(trade binanceTradeMessage) (models.PriceData, error) {
	// Parse price (Binance sends as string!)
	var price float64
	if _, err := fmt.Sscanf(trade.Price, "%f", &price); err != nil {
		return models.PriceData{}, fmt.Errorf("invalid price: %w", err)
	}

	// Parse volume
	var volume float64
	if _, err := fmt.Sscanf(trade.Quantity, "%f", &volume); err != nil {
		return models.PriceData{}, fmt.Errorf("invalid volume: %w", err)
	}

	// Build our domain model
	return models.PriceData{
		Exchange:  models.ExchangeBinance,
		Symbol:    trade.Symbol,
		Price:     price,
		Volume:    volume,
		Timestamp: trade.TradeTime / 1000, // Convert milliseconds → seconds
	}, nil
}
