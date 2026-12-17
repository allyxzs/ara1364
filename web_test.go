package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":13640`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Minas Gerais") {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ara1364-lang") {
		t.Fatalf("page: %d", rec.Code)
	}
}

func TestPlanEndpoint(t *testing.T) {
	h := handler()
	body := `{"theme":"Festa","region":"Bahia","servings":10,"budget":400,"skill":3,"days":4}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/plan", strings.NewReader(body))
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Moqueca") {
		t.Fatalf("plan: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{"region":"Nowhere"}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid region must be 400, got %d", rec.Code)
	}
}
