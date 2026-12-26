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

func TestCheckHandler(t *testing.T) {
	// 1. Servidores falsos
	sano := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer sano.Close()

	roto := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer roto.Close()

	// 2. Config armada en el código, sin archivo
	cfg := Config{
		Servicios: []Servicio{
			{Nombre: "sano", Url: sano.URL},
			{Nombre: "roto", Url: roto.URL},
		},
	}

	// 3. Construir el handler con esa config y llamarlo
	handler := checkHandler(cfg)
	req := httptest.NewRequest(http.MethodGet, "/status", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	// 4. Verificar (te toca)
	if rec.Code != http.StatusOK {
		t.Errorf("código %d, se esperaba 200", rec.Code)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type %q, esperaba application/json", ct)
	}

	var res Respuesta
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("la respuesta no es un JSON válido: %v", err)
	}

	// Fatalf: si no hay exactamente 2, acceder a [1] truena con panic
	if len(res.Respuesta) != 2 {
		t.Fatalf("llegaron %d resultados, se esperaban 2", len(res.Respuesta))
	}

	// Revisar por posición comprueba también el ORDEN
	primero, segundo := res.Respuesta[0], res.Respuesta[1]

	if primero.Name != "sano" || !primero.Up {
		t.Errorf("resultado[0] = %+v, se esperaba sano y arriba", primero)
	}
	if segundo.Name != "roto" || segundo.Up {
		t.Errorf("resultado[1] = %+v, se esperaba roto y abajo", segundo)
	}

}
