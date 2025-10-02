package exchange

import (
	"context"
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
	conn  *websocket.com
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

type BinanceTradeMessage struct {
	EventType string `json:"e"` // "trade"
	EventTime int64  `json:"E"` // Event timestamp (milliseconds)
	Symbol    string `json:"s"` // "BTCUSDT"
	Price     string `json:"p"` // "65432.10" (string in Binance API!)
	Quantity  string `json:"q"` // "0.123" (volume)
	TradeTime int64  `json:"T"` // Trade timestamp (milliseconds)
}

// Implement ExchangeListener interface
func (b *BinanceAdapter) Start(ctx context.Context, handler func(models.PriceData)) error {
	// 1. Connect to WebSocket
	// 2. Subscribe to trading pairs
	// 3. Loop: read messages
	// 4. Parse JSON → models.PriceData
	// 5. Call handler(priceData)
	// 6. Handle errors & reconnection
	// 7. Respect ctx cancellation

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		log.Printf("[Binance] Connecting to %s", b.url)
		conn, _, err := websocket.DefaultDialer.DialContext(ctx, b.url, nil)
		if err != nil {
			log.Printf("[Binance] connection failed: %v. Retrying in 5s...", err)
			time.Sleep(5 * time.Second)
			continue
		}
		b.conn = conn
		log.Println("[Binance] Connected successfully")

		if err := b.subscribe(); err != nil {
			log.Printf("[Binance] Subscription failed: %v", err)
			conn.Close()
			time.Sleep(5 * time.Second)
			continue
		}

		err = b.readMessages(ctx, handler)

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
