package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"marketflow/internal/adapters/outbound/exchange"
	"marketflow/internal/adapters/outbound/postgres"
	"marketflow/internal/domain/models"
	"marketflow/pkg/config"
	"marketflow/pkg/logger"
	"marketflow/pkg/shutdown"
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
		logger.Fatal("Failed to load config", "error", err)
	}

	// set logger config
	logger.SetLevel(cfg.Logging.Level)
	logger.SetFormat(cfg.Logging.Format)

	// Override port if specified
	if *port > 0 {
		cfg.Server.Port = *port
	}

	logger.Info("Configuration loaded successfully")
	logger.Info("Server will listen on", "address", cfg.GetServerAddr())
	logger.Info("PostgreSQL configured", "host", cfg.Postgres.Host, "port", cfg.Postgres.Port, "database", cfg.Postgres.Database)
	logger.Info("Test mode", "enabled", cfg.IsTestModeEnabled())

	ctx, cancel := context.WithCancel(context.Background())

	// Test PostgreSQL connection
	logger.Info("Connecting to PostgreSQL...")
	postgresRepo, err := postgres.NewRepository(ctx, cfg.GetPostgresConnectionString())
	if err != nil {
		logger.Fatal("Failed to connect to PostgreSQL", "error", err)
	}
	defer postgresRepo.Close()

	if err := postgresRepo.Ping(ctx); err != nil {
		logger.Fatal("Failed to ping PostgreSQL", "error", err)
	}
	logger.Info("PostgreSQL connection successful!")

	// Run migrations
	logger.Info("Creating database tables...")
	if err := postgresRepo.CreateTables(ctx); err != nil {
		logger.Fatal("Failed to create tables", "error", err)
	}
	logger.Info("Database tables ready")

	defer cancel()

	// All 5 required trading pairs
	pairs := models.AllTradingPairs()

	// Create channel for price data
	priceDataChan := make(chan models.PriceData, 100)

	// Start price data processor goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case price := <-priceDataChan:
				logger.Info("Price update received",
					"symbol", price.Symbol,
					"exchange", price.Exchange,
					"price", price.Price,
					"volume", price.Volume,
				)
			}
		}
	}()

	logger.Info("Starting unified exchange listener...")
	unifiedAdapter := exchange.CreateLiveAdapter(pairs)
	go func() {
		if err := unifiedAdapter.Start(ctx, priceDataChan); err != nil {
			logger.Error("Unified exchange adapter error", "error", err)
		}
	}()

	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"status":"healthy","exchanges":3}`)
		})
		if err := http.ListenAndServe(cfg.GetServerAddr(), mux); err != nil {
			logger.Fatal("HTTP server error", "error", err)
		}
	}()

	// TODO: Initialize Redis with cfg.Redis
	// TODO: Initialize PostgreSQL with cfg.Postgres
	// TODO: Start test exchanges if mode is test

	// Setup graceful shutdown
	shutdownHandler := shutdown.New(5 * time.Second)

	// Register cleanup functions
	shutdownHandler.Register(func() error {
		logger.Info("Canceling context...")
		cancel()
		return nil
	})

	// Wait for shutdown signal
	shutdownHandler.Wait()
}

func printUsage() {
	fmt.Print(`Usage:
  marketflow [--port <N>]
  marketflow --help

Options:
  --port N        Port number (overrides config)
  --help          Show this help message
`)
}
