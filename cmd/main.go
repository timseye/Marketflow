package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"marketflow/internal/adapters/exchanges"
	"marketflow/internal/domain/models"
	"marketflow/internal/infrastructure/config"
)

func main() {
	// Parse flags
	var (
		configPath = flag.String("config", "config.json", "Path to configuration file")
		port       = flag.Int("port", 0, "Server port (overrides config)")
		showHelp   = flag.Bool("help", false, "Show usage information")
	)
	flag.Parse()

	// Show help
	if *showHelp {
		printUsage()
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
		os.Exit(1)
	}

	// Override port if specified
	if *port > 0 {
		cfg.Server.Port = *port
	}

	log.Printf("Configuration loaded successfully")
	log.Printf("Server will listen on %s", cfg.Server.GetAddr())
	log.Printf("PostgreSQL: %s:%d/%s", cfg.Postgres.Host, cfg.Postgres.Port, cfg.Postgres.Database)
	log.Printf("Test mode: %v", cfg.IsTestModeEnabled())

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

	// Start live exchanges (for now, hardcoded - will be configurable later)
	log.Println("Starting live exchanges...")
	binance := exchanges.NewBinanceAdapter(pairs)
	go binance.Start(ctx, handler)

	bybit := exchanges.NewBybitAdapter(pairs)
	go bybit.Start(ctx, handler)

	coinbase := exchanges.NewCoinbaseAdapter(pairs)
	go coinbase.Start(ctx, handler)

	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"status":"healthy","exchanges":3}`)
		})
		log.Fatal(http.ListenAndServe(cfg.Server.GetAddr(), mux))
	}()

	// TODO: Initialize Redis with cfg.Redis
	// TODO: Initialize PostgreSQL with cfg.Postgres
	// TODO: Start test exchanges if mode is test

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
	cancel()
	time.Sleep(2 * time.Second)
	log.Println("Shutdown complete")
}

func printUsage() {
	fmt.Print(`Usage:
  marketflow [--port <N>] [--config <path>]
  marketflow --help

Options:
  --port N        Port number (overrides config)
  --config PATH   Path to config file (default: config.json)
  --help          Show this help message
`)
}
