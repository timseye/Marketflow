package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	httpAdapter "marketflow/internal/adapters/inbound/http"
	"marketflow/internal/adapters/outbound/postgres"
	redisAdapter "marketflow/internal/adapters/outbound/redis"
	"marketflow/internal/application/services"
	"marketflow/internal/domain/models"
	"marketflow/pkg/config"
	"marketflow/pkg/logger"
	"marketflow/pkg/shutdown"
)

func main() {
	configPath := flag.String("config", "config.json", "Path to configuration file")
	port := flag.Int("port", 0, "Server port (overrides config)")
	showHelp := flag.Bool("help", false, "Show usage information")
	flag.Parse()

	if *showHelp {
		printUsage()
		os.Exit(0)
	}

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		logger.Fatal("Failed to load config", "error", err)
	}

	logger.SetLevel(cfg.Logging.Level)
	logger.SetFormat(cfg.Logging.Format)
	structuredLogger := logger.GetLogger()

	if *port > 0 {
		cfg.Server.Port = *port
	}

	logger.Info("Configuration loaded successfully")
	logger.Info("Server will listen on", "address", cfg.GetServerAddr())
	logger.Info("PostgreSQL configured", "host", cfg.Postgres.Host, "port", cfg.Postgres.Port, "database", cfg.Postgres.Database)
	logger.Info("Redis configured", "address", cfg.GetRedisAddr())
	logger.Info("Test mode", "enabled", cfg.IsTestModeEnabled())

	ctx := context.Background()

	logger.Info("Connecting to PostgreSQL...")
	postgresRepo, err := postgres.NewRepository(ctx, cfg.GetPostgresConnectionString())
	if err != nil {
		logger.Fatal("Failed to connect to PostgreSQL", "error", err)
	}

	if err := postgresRepo.Ping(ctx); err != nil {
		postgresRepo.Close()
		logger.Fatal("Failed to ping PostgreSQL", "error", err)
	}
	logger.Info("PostgreSQL connection successful!")

	logger.Info("Ensuring database schema is ready...")
	if err := postgresRepo.CreateTables(ctx); err != nil {
		postgresRepo.Close()
		logger.Fatal("Failed to create tables", "error", err)
	}
	logger.Info("Database schema ready")

	logger.Info("Connecting to Redis...")
	redisRepo := redisAdapter.NewRedisAdapter(cfg.GetRedisAddr())
	if err := redisRepo.Ping(ctx); err != nil {
		postgresRepo.Close()
		logger.Fatal("Failed to connect to Redis", "error", err)
	}
	logger.Info("Redis connection successful!")

	pairs := models.AllTradingPairs()

	distributor := services.NewDistributor(
		structuredLogger.With("component", "distributor"),
		redisRepo,
		postgresRepo,
		pairs,
	)

	server := httpAdapter.NewServer(
		structuredLogger.With("component", "http"),
		cfg.GetServerAddr(),
		distributor.GetHealthChecker(),
		distributor.GetModeManager(),
		distributor,
	)

	if err := distributor.Start(); err != nil {
		redisRepo.Close()
		postgresRepo.Close()
		logger.Fatal("Failed to start system services", "error", err)
	}

	go func() {
		if err := server.Start(); err != nil {
			logger.Fatal("HTTP server error", "error", err)
		}
	}()

	shutdownHandler := shutdown.New(5 * time.Second)

	shutdownHandler.Register(func() error {
		logger.Info("Stopping HTTP server...")
		return server.Stop()
	})

	shutdownHandler.Register(func() error {
		logger.Info("Stopping system services...")
		distributor.Stop()
		return nil
	})

	shutdownHandler.Register(func() error {
		logger.Info("Closing Redis connection...")
		return redisRepo.Close()
	})

	shutdownHandler.Register(func() error {
		logger.Info("Closing PostgreSQL connection pool...")
		postgresRepo.Close()
		return nil
	})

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
