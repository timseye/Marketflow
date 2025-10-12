package http

import (
	"encoding/json"
	"net/http"
)

// HandleHealth handles GET /health
func (s *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	health := s.healthChecker.CheckHealth(r.Context())

	w.Header().Set("Content-Type", "application/json")

	if health.Status != "healthy" {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	if err := json.NewEncoder(w).Encode(health); err != nil {
		s.logger.Error("Failed to encode health response", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// HandleSwitchToTest handles POST /mode/test
func (s *Server) HandleSwitchToTest(w http.ResponseWriter, r *http.Request) {
	if err := s.modeManager.SwitchToTestMode(); err != nil {
		s.logger.Error("Failed to switch to test mode", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"status":  "success",
		"mode":    "test",
		"message": "Switched to test mode",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		s.logger.Error("Failed to encode response", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	s.logger.Info("Switched to test mode via API")
}

// HandleSwitchToLive handles POST /mode/live
func (s *Server) HandleSwitchToLive(w http.ResponseWriter, r *http.Request) {
	if err := s.modeManager.SwitchToLiveMode(); err != nil {
		s.logger.Error("Failed to switch to live mode", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"status":  "success",
		"mode":    "live",
		"message": "Switched to live mode",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		s.logger.Error("Failed to encode response", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	s.logger.Info("Switched to live mode via API")
}

// HandleStatus handles GET /status
func (s *Server) HandleStatus(w http.ResponseWriter, r *http.Request) {
	status := s.distributor.GetStatus()

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(status); err != nil {
		s.logger.Error("Failed to encode status response", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}
