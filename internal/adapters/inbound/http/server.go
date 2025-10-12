package http

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"marketflow/internal/application/services"
)

// Server handles HTTP server setup, middleware, and graceful shutdown
type Server struct {
	logger        *slog.Logger
	server        *http.Server
	healthChecker *services.HealthChecker
	modeManager   *services.ModeManager
	distributor   *services.Distributor
	market        *services.MarketService
}

// NewServer creates a new HTTP server
func NewServer(logger *slog.Logger, addr string, healthChecker *services.HealthChecker, modeManager *services.ModeManager, distributor *services.Distributor, market *services.MarketService) *Server {
	s := &Server{
		logger:        logger,
		healthChecker: healthChecker,
		modeManager:   modeManager,
		distributor:   distributor,
		market:        market,
	}

	mux := http.NewServeMux()
	s.setupRoutes(mux)

	s.server = &http.Server{
		Addr:         addr,
		Handler:      s.loggingMiddleware(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	return s
}

// Start starts the HTTP server
func (s *Server) Start() error {
	s.logger.Info("Starting HTTP server", "addr", s.server.Addr)

	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}
	return nil
}

// Stop gracefully stops the HTTP server
func (s *Server) Stop() error {
	s.logger.Info("Stopping HTTP server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		s.logger.Error("Failed to shutdown server gracefully", "error", err)
		return err
	}

	s.logger.Info("HTTP server stopped")
	return nil
}

// setupRoutes configures all HTTP routes
func (s *Server) setupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", s.HandleHealth)

	mux.HandleFunc("POST /mode/test", s.HandleSwitchToTest)
	mux.HandleFunc("POST /mode/live", s.HandleSwitchToLive)

	mux.HandleFunc("GET /status", s.HandleStatus)

	// Price query endpoints
	mux.HandleFunc("GET /prices/latest/{exchange}/{symbol}", s.HandleLatestPriceByExchange)
	mux.HandleFunc("GET /prices/latest/{symbol}", s.HandleLatestPriceBySymbol)
	mux.HandleFunc("GET /prices/highest/{exchange}/{symbol}", s.HandleHighestPriceByExchange)
	mux.HandleFunc("GET /prices/highest/{symbol}", s.HandleHighestPriceBySymbol)
	mux.HandleFunc("GET /prices/lowest/{exchange}/{symbol}", s.HandleLowestPriceByExchange)
	mux.HandleFunc("GET /prices/lowest/{symbol}", s.HandleLowestPriceBySymbol)
	mux.HandleFunc("GET /prices/average/{exchange}/{symbol}", s.HandleAveragePriceByExchange)
	mux.HandleFunc("GET /prices/average/{symbol}", s.HandleAveragePriceBySymbol)
	mux.HandleFunc("GET /prices/summary", s.HandleGetPriceSummary)
}

// loggingMiddleware logs HTTP requests
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		s.logger.Debug("HTTP request", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start), "remote_addr", r.RemoteAddr)
	})
}
