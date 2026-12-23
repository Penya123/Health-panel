package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	healthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("código %d, esperaba 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type %q, esperaba application/json", ct)
	}

	var h health
	if err := json.NewDecoder(rec.Body).Decode(&h); err != nil {
		t.Fatalf("la respuesta no es JSON válido: %v", err)
	}
	if h.Status != "ok" {
		t.Errorf("status %q, esperaba ok", h.Status)
	}
}
