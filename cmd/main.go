package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"marketflow/internal/adapters/exchange"
	"marketflow/internal/domain/models"
)

func main() {
	// Parse flags
	testMode := flag.Bool("test", false, "Run in test mode with mock exchanges")
	flag.Parse()

	// Determine mode
	mode := models.ModeLive
	if *testMode {
		mode = models.ModeTest
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// All 5 required trading pairs
	pairs := models.AllTradingPairs()

	handler := func(price models.PriceData) {
		log.Printf("[PRICE] %s on %s: $%.2f (volume: %.4f)",
			price.Symbol,
			price.Exchange,
			price.Price,
			price.Volume,
		)
	}

	switch mode {
	case models.ModeTest:
		log.Println("Mode: test")
		// TODO: start mock exchange servers when implemented

	case models.ModeLive:
		log.Println("Mode: live")
		binance := exchange.NewBinanceAdapter(pairs)
		go binance.Start(ctx, handler)

		bybit := exchange.NewBybitAdapter(pairs)
		go bybit.Start(ctx, handler)

		coinbase := exchange.NewCoinbaseAdapter(pairs)
		go coinbase.Start(ctx, handler)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	cancel()
	time.Sleep(2 * time.Second)
}
