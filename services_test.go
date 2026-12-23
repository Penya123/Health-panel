package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRevisar(t *testing.T) {
	sano := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer sano.Close()

	roto := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer roto.Close()

	lento := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(4 * time.Second) // más que el timeout de 3s del cliente
	}))
	defer lento.Close()

	// Un servidor que se levanta y se apaga: su URL queda "muerta" (connection refused)
	apagado := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	urlApagado := apagado.URL
	apagado.Close()

	casos := []struct {
		nombre string
		url    string
		arriba bool
		codigo int
	}{
		{"sano", sano.URL, true, 200},
		{"roto", roto.URL, false, 500},
		{"lento", lento.URL, false, 0},
		{"apagado", urlApagado, false, 0},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := Revisar(Servicio{Nombre: c.nombre, Url: c.url})

			if got.Name != c.nombre {
				t.Errorf("nombre %q, esperaba %q", got.Name, c.nombre)
			}
			if got.Up != c.arriba {
				t.Errorf("Up = %v, esperaba %v", got.Up, c.arriba)
			}
			if got.StatusCode != c.codigo {
				t.Errorf("StatusCode = %d, esperaba %d", got.StatusCode, c.codigo)
			}
		})
	}
}

func TestCargarConfig(t *testing.T) {
	dir := t.TempDir() // carpeta temporal que Go borra al terminar

	t.Run("yaml válido", func(t *testing.T) {
		ruta := filepath.Join(dir, "ok.yaml")
		contenido := `servicios:
  - nombre: "Grafana"
    url: "http://localhost:3000/api/health"
`
		if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}

		cfg, err := cargarConfig(ruta)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(cfg.Servicios) != 1 {
			t.Fatalf("leí %d servicios, esperaba 1", len(cfg.Servicios))
		}
		s := cfg.Servicios[0]
		if s.Nombre != "Grafana" || s.Url != "http://localhost:3000/api/health" {
			t.Errorf("servicio leído mal: %+v", s)
		}
	})

	t.Run("yaml roto", func(t *testing.T) {
		ruta := filepath.Join(dir, "roto.yaml")
		if err := os.WriteFile(ruta, []byte("servicios: [esto no cierra"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := cargarConfig(ruta); err == nil {
			t.Error("esperaba un error con YAML inválido y no hubo")
		}
	})

	t.Run("archivo no existe", func(t *testing.T) {
		if _, err := cargarConfig(filepath.Join(dir, "no-existe.yaml")); err == nil {
			t.Error("esperaba un error con un archivo inexistente y no hubo")
		}
	})
}
