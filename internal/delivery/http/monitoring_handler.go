package http

import (
	"encoding/json"
	stdhttp "net/http"
	"strings"

	"goproxy/internal/domain"
)

type MonitoringHandler struct {
	collector domain.MonitoringCollector
}

func NewMonitoringHandler(collector domain.MonitoringCollector) *MonitoringHandler {
	return &MonitoringHandler{collector: collector}
}

func (h *MonitoringHandler) RegisterRoutes(mux *stdhttp.ServeMux, prefix string) {
	if prefix == "" {
		prefix = "/metrics"
	}
	prefix = strings.TrimRight(prefix, "/")

	mux.HandleFunc(prefix, h.GetMetrics)
	mux.HandleFunc(prefix+"/health", h.GetHealth)
	mux.HandleFunc(prefix+"/upstreams", h.GetUpstreams)
}

// HealthResponse swagger:model
type HealthResponse struct {
	Status        string `json:"status"`
	StartedAt     string `json:"started_at"`
	UptimeSeconds int64  `json:"uptime_seconds"`
}

// Upstream swagger:model
type Upstream struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Healthy  bool   `json:"healthy"`
	Requests int64  `json:"requests"`
	Failures int64  `json:"failures"`
}

// MetricsSnapshot swagger:model
type MetricsSnapshot struct {
	StartedAt        string     `json:"started_at"`
	UptimeSeconds    int64      `json:"uptime_seconds"`
	Upstreams        []Upstream `json:"upstreams"`
	TotalRequests    int64      `json:"total_requests"`
	ActiveConnections int64     `json:"active_connections"`
}

// GetMetrics godoc
//
//	@Summary		Получить все метрики
//	@Description	Возвращает snapshot мониторинга
//	@Tags			Monitoring
//	@Produce		json
//	@Success		200	{object}	MetricsSnapshot
//	@Failure		405	{object}	ErrorResponse
//	@Router			/metrics [get]
func (h *MonitoringHandler) GetMetrics(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if r.Method != stdhttp.MethodGet {
		writeJSON(w, stdhttp.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	writeJSON(w, stdhttp.StatusOK, h.collector.Snapshot())
}

// GetHealth godoc
//
//	@Summary		Проверка состояния сервиса
//	@Description	Возвращает health-check сервиса
//	@Tags			Monitoring
//	@Produce		json
//	@Success		200	{object}	HealthResponse
//	@Failure		405	{object}	ErrorResponse
//	@Router			/metrics/health [get]
func (h *MonitoringHandler) GetHealth(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if r.Method != stdhttp.MethodGet {
		writeJSON(w, stdhttp.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	snapshot := h.collector.Snapshot()

	writeJSON(w, stdhttp.StatusOK, map[string]any{
		"status":         "ok",
		"started_at":     snapshot.StartedAt,
		"uptime_seconds": snapshot.UptimeSeconds,
	})
}

// GetUpstreams godoc
//
//	@Summary		Получить upstream-сервера
//	@Description	Возвращает список upstream-серверов и их состояние
//	@Tags			Monitoring
//	@Produce		json
//	@Success		200	{array}	Upstream
//	@Failure		405	{object}	ErrorResponse
//	@Router			/metrics/upstreams [get]
func (h *MonitoringHandler) GetUpstreams(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if r.Method != stdhttp.MethodGet {
		writeJSON(w, stdhttp.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	writeJSON(w, stdhttp.StatusOK, h.collector.Snapshot().Upstreams)
}

func writeJSON(w stdhttp.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}