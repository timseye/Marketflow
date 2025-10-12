package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net"
	"time"

	"marketflow/internal/domain/models"
)

// TestGenerator generates synthetic test data
type TestGenerator struct {
	pairs      []models.TradingPair
	exchanges  []models.Exchange
	basePrices map[models.TradingPair]float64
	volatility float64
}

// NewTestGenerator creates a new test data generator
func NewTestGenerator(pairs []models.TradingPair) *TestGenerator {
	basePrices := map[models.TradingPair]float64{
		models.PairBTCUSDT:  100000.0,
		models.PairETHUSDT:  3000.0,
		models.PairSOLUSDT:  200.0,
		models.PairDOGEUSDT: 0.30,
		models.PairTONUSDT:  4.0,
	}

	return &TestGenerator{
		pairs:      pairs,
		exchanges:  []models.Exchange{models.Exchange1, models.Exchange2, models.Exchange3},
		basePrices: basePrices,
		volatility: 0.02,
	}
}

// StartTestServers starts TCP servers on ports 40101, 40102, 40103
func (t *TestGenerator) StartTestServers(ctx context.Context) error {
	ports := []string{"40101", "40102", "40103"}

	for i, port := range ports {
		go func(port string, exchangeID int) {
			if err := t.startServer(ctx, port, t.exchanges[exchangeID]); err != nil {
				log.Printf("Test server on port %s failed: %v", port, err)
			}
		}(port, i)
	}

	<-ctx.Done()
	return ctx.Err()
}

func (t *TestGenerator) startServer(ctx context.Context, port string, exchange models.Exchange) error {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %w", port, err)
	}
	defer listener.Close()

	log.Printf("Test exchange server started on port %s for %v", port, exchange)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection on port %s: %v", port, err)
			continue
		}

		go t.handleConnection(ctx, conn, exchange)
	}
}

func (t *TestGenerator) handleConnection(ctx context.Context, conn net.Conn, exchange models.Exchange) {
	defer conn.Close()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for _, pair := range t.pairs {
				message := t.generateMessage(pair)
				data, _ := json.Marshal(message)
				fmt.Fprintf(conn, "%s\n", data)
			}
		}
	}
}

func (t *TestGenerator) generateMessage(pair models.TradingPair) map[string]interface{} {
	basePrice := t.basePrices[pair]
	change := rand.NormFloat64() * t.volatility * basePrice
	newPrice := basePrice + change

	if newPrice <= 0 {
		newPrice = basePrice * 0.01
	}

	t.basePrices[pair] = newPrice

	return map[string]interface{}{
		"symbol":    string(pair),
		"price":     newPrice,
		"timestamp": time.Now().UnixMilli(),
	}
}
