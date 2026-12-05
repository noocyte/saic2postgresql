package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServeMetrics(t *testing.T) {
	h := NewHealthCheck(30)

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
