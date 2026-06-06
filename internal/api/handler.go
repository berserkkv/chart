package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"chart/internal/service"
	"chart/internal/types"
)

// Handler serves JSON chart endpoints and static assets.
type Handler struct {
	charts *service.ChartService
}

// NewHandler creates API handlers.
func NewHandler(charts *service.ChartService) *Handler {
	return &Handler{charts: charts}
}

// Register mounts routes on mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/chart", h.handleChart)
	mux.HandleFunc("/api/sync", h.handleSync)
	mux.HandleFunc("/api/meta", h.handleMeta)
}

func (h *Handler) handleChart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	symbol := strings.ToUpper(r.URL.Query().Get("symbol"))
	interval := types.Interval(r.URL.Query().Get("interval"))
	if symbol == "" {
		symbol = "BTCUSDT"
	}
	if interval == "" {
		interval = types.Interval4h
	}
	if !interval.Valid() {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid interval"})
		return
	}

	resp, err := h.charts.GetChart(r.Context(), symbol, interval)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	symbol := strings.ToUpper(r.URL.Query().Get("symbol"))
	interval := types.Interval(r.URL.Query().Get("interval"))
	if symbol == "" {
		symbol = "BTCUSDT"
	}
	if interval == "" {
		interval = types.Interval4h
	}
	if !interval.Valid() {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid interval"})
		return
	}

	status, err := h.charts.Sync(r.Context(), symbol, interval)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (h *Handler) handleMeta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"symbols":   []string{"BTCUSDT", "ETHUSDT", "SOLUSDT", "BNBUSDT"},
		"intervals": types.SupportedIntervals,
	})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// CORSMiddleware allows local dev cross-origin access.
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
