package http

import (
	"net/http"
)

// HandleHealth handles GET /health
func (s *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	health := s.healthChecker.CheckHealth(r.Context())

	statusCode := http.StatusOK
	if health.Status != "healthy" {
		statusCode = http.StatusServiceUnavailable
	}

	writeJSON(w, health, statusCode)
}

// HandleSwitchToTest handles POST /mode/test
func (s *Server) HandleSwitchToTest(w http.ResponseWriter, r *http.Request) {
	if err := s.modeManager.SwitchToTestMode(); err != nil {
		s.logger.Error("Failed to switch to test mode", "error", err)
		writeError(w, err, http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"status":  "success",
		"mode":    "test",
		"message": "Switched to test mode",
	}

	writeJSON(w, response, http.StatusOK)
	s.logger.Info("Switched to test mode via API")
}

// HandleSwitchToLive handles POST /mode/live
func (s *Server) HandleSwitchToLive(w http.ResponseWriter, r *http.Request) {
	if err := s.modeManager.SwitchToLiveMode(); err != nil {
		s.logger.Error("Failed to switch to live mode", "error", err)
		writeError(w, err, http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"status":  "success",
		"mode":    "live",
		"message": "Switched to live mode",
	}

	writeJSON(w, response, http.StatusOK)
	s.logger.Info("Switched to live mode via API")
}

// HandleStatus handles GET /status
func (s *Server) HandleStatus(w http.ResponseWriter, r *http.Request) {
	status := s.distributor.GetStatus()
	writeJSON(w, status, http.StatusOK)
}
