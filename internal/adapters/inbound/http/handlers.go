package http

import (
	"encoding/json"
	"net/http"
	"time"

	"marketflow/internal/domain/models"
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

// HandleGetLatestPrice handles GET /prices/latest?symbol=BTCUSDT[&exchange=exchange1]
func (s *Server) HandleGetLatestPrice(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	symbol := q.Get("symbol")
	if symbol == "" {
		http.Error(w, "missing required query param: symbol", http.StatusBadRequest)
		return
	}

	exchangeStr := q.Get("exchange")
	ctx := r.Context()

	var (
		result models.PriceData
		err    error
	)

	if exchangeStr != "" {
		ex := models.Exchange(exchangeStr)
		result, err = s.market.GetLatestPriceByExchange(ctx, symbol, ex)
	} else {
		result, err = s.market.GetLatestPrice(ctx, symbol)
	}

	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		s.logger.Error("Failed to get latest price", "error", err, "symbol", symbol, "exchange", exchangeStr)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(result)
}

// HandleGetPriceSummary handles GET /prices/summary?symbol=BTCUSDT[&exchange=exchange1][&period=1m]
func (s *Server) HandleGetPriceSummary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	symbol := q.Get("symbol")
	if symbol == "" {
		http.Error(w, "missing required query param: symbol", http.StatusBadRequest)
		return
	}

	periodStr := q.Get("period")
	var period time.Duration
	var err error
	if periodStr == "" {
		period = time.Minute
	} else {
		period, err = time.ParseDuration(periodStr)
		if err != nil {
			http.Error(w, "invalid period; expected Go duration like 30s, 5m, 1h", http.StatusBadRequest)
			return
		}
	}

	var exchangeFilter *models.Exchange
	if ex := q.Get("exchange"); ex != "" {
		e := models.Exchange(ex)
		exchangeFilter = &e
	}

	summary, svcErr := s.market.GetPriceSummary(r.Context(), symbol, period, exchangeFilter)
	w.Header().Set("Content-Type", "application/json")
	if svcErr != nil {
		s.logger.Error("Failed to get price summary", "error", svcErr, "symbol", symbol, "period", period.String())
		http.Error(w, svcErr.Error(), http.StatusBadRequest)
		return
	}

	// include metadata in response
	resp := map[string]any{
		"symbol": symbol,
		"period": period.String(),
		"exchange": func() any {
			if exchangeFilter != nil {
				return string(*exchangeFilter)
			}
			return nil
		}(),
		"highest": summary.Highest,
		"lowest":  summary.Lowest,
		"average": summary.Average,
		"count":   summary.Count,
	}
	_ = json.NewEncoder(w).Encode(resp)
}
