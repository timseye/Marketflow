package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"marketflow/internal/adapters/exchange"
	"marketflow/internal/adapters/web"
	"marketflow/internal/domain/models"
)

func main() {
	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Define trading pairs to track
	pairs := []models.TradingPair{
		models.PairBTCUSDT,
		models.PairETHUSDT,
	}

	// Create Binance adapter
	binance := exchange.NewBinanceAdapter(pairs)

	// Start listening in a goroutine
	go func() {
		err := binance.Start(ctx, func(price models.PriceData) {
			// This handler is called for each price update
			log.Printf("[PRICE] %s on %s: $%.2f (volume: %.4f) at %d",
				price.Symbol,
				price.Exchange,
				price.Price,
				price.Volume,
				price.Timestamp,
			)
		})
		if err != nil {
			log.Printf("Binance stopped: %v", err)
		}
	}()

	adresses := []string{"localhost:40101", "localhost:40102", "localhost:40103"}
	for _, addr := range adresses {
		go web.HandleConnection(addr)
	}

	// Wait for interrupt signal (Ctrl+C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
	cancel() // Cancel context → stops adapter

	// Give time for cleanup
	time.Sleep(2 * time.Second)
	log.Println("Shutdown complete")
}
