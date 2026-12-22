package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// Health statuses returned by /healthz. statusOK and statusStarting are a 200,
// the rest a 503.
const (
	statusOK           = "ok"
	statusStarting     = "starting"     // connected, no message yet, still within the threshold
	statusDisconnected = "disconnected" // no working connection or subscription
	statusNoMessages   = "no_messages"  // no message since startup, e.g. a wrong topic prefix
	statusStale        = "stale"        // silent during a drive or charge
)

// HealthCheck tracks MQTT liveness and exposes an HTTP /healthz endpoint.
//
// A parked car may not publish for a day, so silence only counts as a problem
// during a drive or charge.
type HealthCheck struct {
	mu              sync.RWMutex
	lastMessageTime time.Time
	connected       func() bool // nil until the MQTT client exists
	staleThreshold  time.Duration
	startTime       time.Time
	vehicleState    func() State
}

// HealthResponse is returned as JSON from /healthz.
type HealthResponse struct {
	Status              string `json:"status"`
	MQTTConnected       bool   `json:"mqtt_connected"`
	VehicleState        string `json:"vehicle_state"`
	LastMessageReceived string `json:"last_message_received"`
	SinceLastMessage    string `json:"since_last_message"`
	Uptime              string `json:"uptime"`
}

// NewHealthCheck creates a new health checker with the given stale threshold.
// vehicleState returns the current state of the vehicle state machine.
func NewHealthCheck(staleMinutes int, vehicleState func() State) *HealthCheck {
	return &HealthCheck{
		staleThreshold: time.Duration(staleMinutes) * time.Minute,
		startTime:      time.Now(),
		vehicleState:   vehicleState,
	}
}

// RecordMessage updates the last message timestamp.
func (h *HealthCheck) RecordMessage() {
	h.mu.Lock()
	h.lastMessageTime = time.Now()
	h.mu.Unlock()
}

// SetConnectionCheck sets the function that reports whether MQTT is connected
// and subscribed.
func (h *HealthCheck) SetConnectionCheck(connected func() bool) {
	h.mu.Lock()
	h.connected = connected
	h.mu.Unlock()
}

// check evaluates the current health.
func (h *HealthCheck) check() HealthResponse {
	h.mu.RLock()
	lastMsg := h.lastMessageTime
	connected := h.connected
	h.mu.RUnlock()

	state := h.vehicleState()
	resp := HealthResponse{
		MQTTConnected:       connected != nil && connected(),
		VehicleState:        state.String(),
		LastMessageReceived: "never",
		SinceLastMessage:    "n/a",
		Uptime:              time.Since(h.startTime).Truncate(time.Second).String(),
	}
	if !lastMsg.IsZero() {
		resp.LastMessageReceived = lastMsg.Format(time.RFC3339)
		resp.SinceLastMessage = time.Since(lastMsg).Truncate(time.Second).String()
	}

	switch {
	case !resp.MQTTConnected:
		resp.Status = statusDisconnected
	case lastMsg.IsZero() && time.Since(h.startTime) >= h.staleThreshold:
		resp.Status = statusNoMessages
	case lastMsg.IsZero():
		resp.Status = statusStarting
	case state != StateParked && time.Since(lastMsg) >= h.staleThreshold:
		resp.Status = statusStale
	default:
		resp.Status = statusOK
	}
	return resp
}

// Healthy reports whether the status maps to HTTP 200.
func (r HealthResponse) Healthy() bool {
	return r.Status == statusOK || r.Status == statusStarting
}

// ServeHTTP handles the /healthz endpoint.
func (h *HealthCheck) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	resp := h.check()

	w.Header().Set("Content-Type", "application/json")
	if resp.Healthy() {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	json.NewEncoder(w).Encode(resp)
}

// ServeMetrics exposes MQTT liveness in Prometheus text format, so an alert can
// use a longer threshold than /healthz (a parked car may be polled only daily).
func (h *HealthCheck) ServeMetrics(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	lastMsg := h.lastMessageTime
	h.mu.RUnlock()

	var last float64
	if !lastMsg.IsZero() {
		last = float64(lastMsg.UnixMilli()) / 1000
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP saic2postgresql_last_mqtt_message_timestamp_seconds Unix time of the last MQTT message under the topic prefix, 0 if none since start.\n")
	fmt.Fprintf(w, "# TYPE saic2postgresql_last_mqtt_message_timestamp_seconds gauge\n")
	fmt.Fprintf(w, "saic2postgresql_last_mqtt_message_timestamp_seconds %.3f\n", last)
	fmt.Fprintf(w, "# HELP saic2postgresql_start_time_seconds Unix time the process started.\n")
	fmt.Fprintf(w, "# TYPE saic2postgresql_start_time_seconds gauge\n")
	fmt.Fprintf(w, "saic2postgresql_start_time_seconds %.3f\n", float64(h.startTime.UnixMilli())/1000)
}

// StartHealthServer starts the HTTP health endpoint in a goroutine.
func (h *HealthCheck) StartHealthServer(ctx context.Context, port int) {
	mux := http.NewServeMux()
	mux.Handle("/healthz", h)
	mux.HandleFunc("/metrics", h.ServeMetrics)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: mux,
	}

	go func() {
		slog.Info("health endpoint started", "port", port, "paths", "/healthz /metrics")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("health server error", "error", err)
		}
	}()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()
}

// StartWatchdog periodically checks the health and logs problems.
func (h *HealthCheck) StartWatchdog(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				h.logHealth()
			}
		}
	}()
}

// logHealth logs one watchdog result: a warning if unhealthy, debug otherwise.
func (h *HealthCheck) logHealth() {
	resp := h.check()
	attrs := []any{
		"vehicle_state", resp.VehicleState,
		"since_last_message", resp.SinceLastMessage,
		"uptime", resp.Uptime,
	}

	switch resp.Status {
	case statusDisconnected:
		slog.Warn("watchdog: MQTT not connected or not subscribed", attrs...)
	case statusNoMessages:
		slog.Warn("watchdog: no MQTT messages received since startup, check MQTT_TOPIC_PREFIX", attrs...)
	case statusStale:
		slog.Warn("watchdog: no MQTT messages during a drive or charge, subscription may be dead",
			append(attrs, "threshold", h.staleThreshold.String())...)
	default:
		slog.Debug("watchdog: MQTT healthy", attrs...)
	}
}
