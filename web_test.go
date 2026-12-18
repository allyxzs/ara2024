package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara2024"`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"avg_score"`) {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
}

func TestPostEndpoint(t *testing.T) {
	body := strings.NewReader(`{"items":[{"name":"x","diameter_mm":600,"distance_m":360,"leak_lpm":1,"blockage_pct":5,"pressure_bar":6}]}`)
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/scan", body))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"count":1`) {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}
}
