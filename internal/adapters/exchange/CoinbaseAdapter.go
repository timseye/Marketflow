package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"marketflow/internal/domain/models"
	"marketflow/internal/domain/ports"

	"github.com/gorilla/websocket"
)

type CoinbaseAdapter struct {
	url   string
	pairs []models.TradingPair
	conn  *websocket.Conn
}

var _ ports.ExchangeListener = (*CoinbaseAdapter)(nil)

func NewCoinbaseAdapter(pairs []models.TradingPair) *CoinbaseAdapter {
	return &CoinbaseAdapter{
		url:   "wss://ws-feed.exchange.coinbase.com", // Different URL!
		pairs: pairs,
	}
}

// Coinbase subscription format is VERY different!
type coinbaseSubscribeMessage struct {
	Type       string   `json:"type"`        // "subscribe"
	ProductIDs []string `json:"product_ids"` // ["BTC-USD", "ETH-USD"]
	Channels   []string `json:"channels"`    // ["matches"]
}

// Coinbase trade message format
type coinbaseTradeMessage struct {
	Type      string `json:"type"`       // "match" or "last_match"
	ProductID string `json:"product_id"` // "BTC-USD"
	Price     string `json:"price"`      // "65432.10"
	Size      string `json:"size"`       // "0.123"
	Time      string `json:"time"`       // "2024-10-02T12:34:56.789Z"
}

func (c *CoinbaseAdapter) Start(ctx context.Context, handler func(models.PriceData)) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		log.Printf("[Coinbase] Connecting to %s", c.url)
		conn, _, err := websocket.DefaultDialer.DialContext(ctx, c.url, nil)
		if err != nil {
			log.Printf("[Coinbase] Connection failed: %v. Retrying in 5s...", err)
			time.Sleep(5 * time.Second)
			continue
		}
		c.conn = conn
		log.Println("[Coinbase] Connected successfully")

		if err := c.subscribe(); err != nil {
			log.Printf("[Coinbase] Subscription failed: %v", err)
			conn.Close()
			time.Sleep(5 * time.Second)
			continue
		}

		err = c.readMessages(ctx, handler)
		log.Printf("[Coinbase] Connection lost: %v. Reconnecting...", err)
		conn.Close()
		time.Sleep(5 * time.Second)
	}
}

func (c *CoinbaseAdapter) subscribe() error {
	// Convert "BTCUSDT" → "BTC-USDT" (Coinbase uses dashes!)
	productIDs := make([]string, len(c.pairs))
	for i, pair := range c.pairs {
		// BTCUSDT → BTC-USDT
		symbol := string(pair)
		if strings.HasSuffix(symbol, "USDT") {
			base := strings.TrimSuffix(symbol, "USDT")
			productIDs[i] = base + "-USDT"
		} else if strings.HasSuffix(symbol, "USD") {
			base := strings.TrimSuffix(symbol, "USD")
			productIDs[i] = base + "-USD"
		} else {
			productIDs[i] = symbol // Fallback
		}
	}

	msg := coinbaseSubscribeMessage{
		Type:       "subscribe",
		ProductIDs: productIDs,
		Channels:   []string{"matches"}, // Trade channel
	}

	log.Printf("[Coinbase] Subscribing to: %v", productIDs)
	if err := c.conn.WriteJSON(msg); err != nil {
		return fmt.Errorf("failed to send subscription: %w", err)
	}

	return nil
}

func (c *CoinbaseAdapter) readMessages(ctx context.Context, handler func(models.PriceData)) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		c.conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read error: %w", err)
		}

		if err := c.handleMessage(message, handler); err != nil {
			log.Printf("[Coinbase] Failed to handle message: %v", err)
		}
	}
}

func (c *CoinbaseAdapter) handleMessage(message []byte, handler func(models.PriceData)) error {
	var trade coinbaseTradeMessage
	if err := json.Unmarshal(message, &trade); err != nil {
		return fmt.Errorf("failed to unmarshal: %w", err)
	}

	// Only process "match" or "last_match" messages
	if trade.Type != "match" && trade.Type != "last_match" {
		return nil // Subscription confirmation or other message
	}

	priceData, err := c.convertToPriceData(trade)
	if err != nil {
		return fmt.Errorf("failed to convert: %w", err)
	}

	handler(priceData)
	return nil
}

func (c *CoinbaseAdapter) convertToPriceData(trade coinbaseTradeMessage) (models.PriceData, error) {
	price, err := strconv.ParseFloat(trade.Price, 64)
	if err != nil {
		return models.PriceData{}, fmt.Errorf("invalid price: %w", err)
	}

	volume, err := strconv.ParseFloat(trade.Size, 64)
	if err != nil {
		return models.PriceData{}, fmt.Errorf("invalid volume: %w", err)
	}

	// Parse timestamp (RFC3339 format)
	timestamp, err := time.Parse(time.RFC3339, trade.Time)
	if err != nil {
		return models.PriceData{}, fmt.Errorf("invalid timestamp: %w", err)
	}

	// Convert "BTC-USD" back to "BTCUSDT" for consistency
	symbol := strings.ReplaceAll(trade.ProductID, "-", "")

	return models.PriceData{
		Exchange:  models.ExchangeCoinbase, // Different exchange!
		Symbol:    symbol,
		Price:     price,
		Volume:    volume,
		Timestamp: timestamp.Unix(),
	}, nil
}
