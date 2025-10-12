package http

import (
	"fmt"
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

// HandleLatestPriceBySymbol handles GET /prices/latest/{symbol}
func (s *Server) HandleLatestPriceBySymbol(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	if symbol == "" {
		writeError(w, fmt.Errorf("missing symbol"), http.StatusBadRequest)
		return
	}

	price, err := s.market.GetLatestPrice(r.Context(), symbol)
	if err != nil {
		s.logger.Error("Failed to get latest price", "error", err, "symbol", symbol)
		writeError(w, err, http.StatusBadRequest)
		return
	}

	writeJSON(w, price, http.StatusOK)
}

// HandleLatestPriceByExchange handles GET /prices/latest/{exchange}/{symbol}
func (s *Server) HandleLatestPriceByExchange(w http.ResponseWriter, r *http.Request) {
	exchangeStr := r.PathValue("exchange")
	symbol := r.PathValue("symbol")
	if exchangeStr == "" || symbol == "" {
		writeError(w, fmt.Errorf("missing exchange or symbol"), http.StatusBadRequest)
		return
	}

	exchange := models.Exchange(exchangeStr)
	price, err := s.market.GetLatestPriceByExchange(r.Context(), symbol, exchange)
	if err != nil {
		s.logger.Error("Failed to get latest price by exchange", "error", err, "symbol", symbol, "exchange", exchangeStr)
		writeError(w, err, http.StatusBadRequest)
		return
	}

	writeJSON(w, price, http.StatusOK)
}

// HandleHighestPriceBySymbol handles GET /prices/highest/{symbol}
func (s *Server) HandleHighestPriceBySymbol(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	if symbol == "" {
		writeError(w, fmt.Errorf("missing symbol"), http.StatusBadRequest)
		return
	}

	period, err := parsePeriodParam(r)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	value, svcErr := s.market.GetHighestPrice(r.Context(), symbol, period)
	if svcErr != nil {
		s.logger.Error("Failed to get highest price", "error", svcErr, "symbol", symbol, "period", period.String())
		writeError(w, svcErr, http.StatusBadRequest)
		return
	}

	writeJSON(w, metricResponse(symbol, nil, period, map[string]float64{"highest": value}), http.StatusOK)
}

// HandleHighestPriceByExchange handles GET /prices/highest/{exchange}/{symbol}
func (s *Server) HandleHighestPriceByExchange(w http.ResponseWriter, r *http.Request) {
	exchangeStr := r.PathValue("exchange")
	symbol := r.PathValue("symbol")
	if exchangeStr == "" || symbol == "" {
		writeError(w, fmt.Errorf("missing exchange or symbol"), http.StatusBadRequest)
		return
	}

	period, err := parsePeriodParam(r)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	exchange := models.Exchange(exchangeStr)
	value, svcErr := s.market.GetHighestPriceByExchange(r.Context(), symbol, exchange, period)
	if svcErr != nil {
		s.logger.Error("Failed to get highest price by exchange", "error", svcErr, "symbol", symbol, "exchange", exchangeStr, "period", period.String())
		writeError(w, svcErr, http.StatusBadRequest)
		return
	}

	writeJSON(w, metricResponse(symbol, &exchange, period, map[string]float64{"highest": value}), http.StatusOK)
}

// HandleLowestPriceBySymbol handles GET /prices/lowest/{symbol}
func (s *Server) HandleLowestPriceBySymbol(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	if symbol == "" {
		writeError(w, fmt.Errorf("missing symbol"), http.StatusBadRequest)
		return
	}

	period, err := parsePeriodParam(r)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	value, svcErr := s.market.GetLowestPrice(r.Context(), symbol, period)
	if svcErr != nil {
		s.logger.Error("Failed to get lowest price", "error", svcErr, "symbol", symbol, "period", period.String())
		writeError(w, svcErr, http.StatusBadRequest)
		return
	}

	writeJSON(w, metricResponse(symbol, nil, period, map[string]float64{"lowest": value}), http.StatusOK)
}

// HandleLowestPriceByExchange handles GET /prices/lowest/{exchange}/{symbol}
func (s *Server) HandleLowestPriceByExchange(w http.ResponseWriter, r *http.Request) {
	exchangeStr := r.PathValue("exchange")
	symbol := r.PathValue("symbol")
	if exchangeStr == "" || symbol == "" {
		writeError(w, fmt.Errorf("missing exchange or symbol"), http.StatusBadRequest)
		return
	}

	period, err := parsePeriodParam(r)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	exchange := models.Exchange(exchangeStr)
	value, svcErr := s.market.GetLowestPriceByExchange(r.Context(), symbol, exchange, period)
	if svcErr != nil {
		s.logger.Error("Failed to get lowest price by exchange", "error", svcErr, "symbol", symbol, "exchange", exchangeStr, "period", period.String())
		writeError(w, svcErr, http.StatusBadRequest)
		return
	}

	writeJSON(w, metricResponse(symbol, &exchange, period, map[string]float64{"lowest": value}), http.StatusOK)
}

// HandleAveragePriceBySymbol handles GET /prices/average/{symbol}
func (s *Server) HandleAveragePriceBySymbol(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	if symbol == "" {
		writeError(w, fmt.Errorf("missing symbol"), http.StatusBadRequest)
		return
	}

	period, err := parsePeriodParam(r)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	value, svcErr := s.market.GetAveragePrice(r.Context(), symbol, period)
	if svcErr != nil {
		s.logger.Error("Failed to get average price", "error", svcErr, "symbol", symbol, "period", period.String())
		writeError(w, svcErr, http.StatusBadRequest)
		return
	}

	writeJSON(w, metricResponse(symbol, nil, period, map[string]float64{"average": value}), http.StatusOK)
}

// HandleAveragePriceByExchange handles GET /prices/average/{exchange}/{symbol}
func (s *Server) HandleAveragePriceByExchange(w http.ResponseWriter, r *http.Request) {
	exchangeStr := r.PathValue("exchange")
	symbol := r.PathValue("symbol")
	if exchangeStr == "" || symbol == "" {
		writeError(w, fmt.Errorf("missing exchange or symbol"), http.StatusBadRequest)
		return
	}

	period, err := parsePeriodParam(r)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	exchange := models.Exchange(exchangeStr)
	value, svcErr := s.market.GetAveragePriceByExchange(r.Context(), symbol, exchange, period)
	if svcErr != nil {
		s.logger.Error("Failed to get average price by exchange", "error", svcErr, "symbol", symbol, "exchange", exchangeStr, "period", period.String())
		writeError(w, svcErr, http.StatusBadRequest)
		return
	}

	writeJSON(w, metricResponse(symbol, &exchange, period, map[string]float64{"average": value}), http.StatusOK)
}

// HandleGetPriceSummary handles GET /prices/summary?symbol=... retained for compatibility
func (s *Server) HandleGetPriceSummary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	symbol := q.Get("symbol")
	if symbol == "" {
		writeError(w, fmt.Errorf("missing required query param: symbol"), http.StatusBadRequest)
		return
	}

	period, err := parsePeriodParamWithDefault(r, time.Minute)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}

	var exchangeFilter *models.Exchange
	if ex := q.Get("exchange"); ex != "" {
		e := models.Exchange(ex)
		exchangeFilter = &e
	}

	summary, svcErr := s.market.GetPriceSummary(r.Context(), symbol, period, exchangeFilter)
	if svcErr != nil {
		s.logger.Error("Failed to get price summary", "error", svcErr, "symbol", symbol, "period", period.String())
		writeError(w, svcErr, http.StatusBadRequest)
		return
	}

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

	writeJSON(w, resp, http.StatusOK)
}

func parsePeriodParam(r *http.Request) (time.Duration, error) {
	return parsePeriodParamWithDefault(r, time.Minute)
}

func parsePeriodParamWithDefault(r *http.Request, fallback time.Duration) (time.Duration, error) {
	periodStr := r.URL.Query().Get("period")
	if periodStr == "" {
		return fallback, nil
	}

	period, err := time.ParseDuration(periodStr)
	if err != nil {
		return 0, fmt.Errorf("invalid period; expected Go duration like 30s, 5m, 1h")
	}
	return period, nil
}

func metricResponse(symbol string, exchange *models.Exchange, period time.Duration, metrics map[string]float64) map[string]any {
	resp := map[string]any{
		"symbol":  symbol,
		"period":  period.String(),
		"metrics": metrics,
	}

	if exchange != nil {
		resp["exchange"] = string(*exchange)
	}

	return resp
}
