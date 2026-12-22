package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func parked() State { return StateParked }

func TestServeMetrics(t *testing.T) {
	h := NewHealthCheck(30, parked)

	rec := httptest.NewRecorder()
	h.ServeMetrics(rec, httptest.NewRequest("GET", "/metrics", nil))
	if !strings.Contains(rec.Body.String(), "saic2postgresql_last_mqtt_message_timestamp_seconds 0.000\n") {
		t.Fatalf("want 0 before any message, got:\n%s", rec.Body.String())
	}

	h.RecordMessage()
	rec = httptest.NewRecorder()
	h.ServeMetrics(rec, httptest.NewRequest("GET", "/metrics", nil))
	body := rec.Body.String()
	if strings.Contains(body, "saic2postgresql_last_mqtt_message_timestamp_seconds 0.000\n") {
		t.Fatalf("timestamp not updated:\n%s", body)
	}
	if !strings.Contains(body, "saic2postgresql_start_time_seconds ") {
		t.Fatalf("start time missing:\n%s", body)
	}
}

func TestHealth(t *testing.T) {
	const ago = -10 * time.Hour
	tests := []struct {
		name       string
		state      State
		connected  bool
		started    time.Duration
		lastMsg    time.Duration // 0 = never
		wantStatus string
		wantCode   int
		wantWarn   bool
	}{
		{"parked and silent for hours", StateParked, true, ago, ago, statusOK, 200, false},
		{"parked, connection lost", StateParked, false, ago, -time.Minute, statusDisconnected, 503, true},
		{"driving, recent message", StateDriving, true, ago, -time.Minute, statusOK, 200, false},
		{"silent mid-drive", StateDriving, true, ago, -31 * time.Minute, statusStale, 503, true},
		{"silent mid-charge", StateCharging, true, ago, -31 * time.Minute, statusStale, 503, true},
		{"just started, no message yet", StateParked, true, -time.Minute, 0, statusStarting, 200, false},
		{"no message since startup", StateParked, true, ago, 0, statusNoMessages, 503, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			old := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
			defer slog.SetDefault(old)

			h := NewHealthCheck(30, func() State { return tt.state })
			h.SetConnectionCheck(func() bool { return tt.connected })
			h.startTime = time.Now().Add(tt.started)
			if tt.lastMsg != 0 {
				h.lastMessageTime = time.Now().Add(tt.lastMsg)
			}

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
			var resp HealthResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if resp.Status != tt.wantStatus || rec.Code != tt.wantCode {
				t.Errorf("got %s/%d, want %s/%d", resp.Status, rec.Code, tt.wantStatus, tt.wantCode)
			}

			h.logHealth()
			if got := strings.Contains(logs.String(), "level=WARN"); got != tt.wantWarn {
				t.Errorf("warned = %v, want %v: %s", got, tt.wantWarn, logs.String())
			}
		})
	}
}

func TestHealthBeforeMQTTClientExists(t *testing.T) {
	if got := NewHealthCheck(30, parked).check().Status; got != statusDisconnected {
		t.Errorf("status = %s, want %s", got, statusDisconnected)
	}
}
