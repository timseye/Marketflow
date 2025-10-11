package shutdown

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"marketflow/pkg/logger"
)

// Shutdown handles graceful shutdown of the application
type Shutdown struct {
	callbacks []func() error
	timeout   time.Duration
	mu        sync.Mutex
}

// New creates a new graceful shutdown handler
func New(timeout time.Duration) *Shutdown {
	return &Shutdown{
		callbacks: make([]func() error, 0),
		timeout:   timeout,
	}
}

// Register adds a cleanup function to be called during shutdown
func (s *Shutdown) Register(fn func() error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.callbacks = append(s.callbacks, fn)
}

// Wait waits for a shutdown signal and executes all cleanup functions
func (s *Shutdown) Wait() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	logger.Info("Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		s.mu.Lock()
		defer s.mu.Unlock()

		for i := len(s.callbacks) - 1; i >= 0; i-- {
			if err := s.callbacks[i](); err != nil {
				logger.Error("Error during shutdown", "error", err)
			}
		}
	}()

	select {
	case <-done:
		logger.Info("Shutdown complete")
	case <-ctx.Done():
		logger.Warn("Shutdown timeout exceeded")
	}
}
