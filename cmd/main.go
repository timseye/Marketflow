package main

import (
	"flag"
	"fmt"
	"log/slog"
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

	// TODO: Initialize Redis adapter with cfg.Redis
	// TODO: Initialize PostgreSQL adapter with cfg.Postgres
	// For now, using mock repos - these should be replaced with actual implementations
	cacheRepo := &MockCacheRepository{}
	storageRepo := &MockStorageRepository{}

	// Create services
	distributor := services.NewDistributor(
		structuredLogger.With("component", "distributor"), cacheRepo, storageRepo, pairs)

	// Create HTTP server with direct service dependencies
	server := httpAdapter.NewServer(
		structuredLogger.With("component", "http"),
		cfg.GetServerAddr(),
		distributor.GetHealthChecker(),
		distributor.GetModeManager(),
		distributor,
	)

	if err := distributor.Start(); err != nil {
		logger.Fatal("Failed to start system services", "error", err)
	}

	// Start HTTP server in goroutine
	go func() {
		if err := server.Start(); err != nil {
			logger.Fatal("HTTP server error", "error", err)
		}
	}()

	// Setup graceful shutdown
	shutdownHandler := shutdown.New(5 * time.Second)

	// Register cleanup functions
	shutdownHandler.Register(func() error {
		logger.Info("Stopping HTTP server...")
		return server.Stop()
	})

	shutdownHandler.Register(func() error {
		logger.Info("Stopping system services...")
		distributor.Stop()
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
