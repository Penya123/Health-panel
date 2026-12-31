package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

func cargarConfig(ruta string) (Config, error) {
	var s Config

	data, err := os.ReadFile(ruta)
	if err != nil {
		return s, fmt.Errorf("no se pudo leer %s: %w", ruta, err)
	}
	if err := yaml.Unmarshal(data, &s); err != nil {
		return s, fmt.Errorf("hubo un error al leer el yaml: %w", err)
	}

	return s, nil
}

func Revisar(s Servicio) Status {
	cliente := &http.Client{Timeout: 3 * time.Second}

	resp, err := cliente.Get(s.Url)
	if err != nil {
		fmt.Println("Caido: ", err)
		return Status{Name: s.Nombre, Up: false, StatusCode: 0}
	}

	defer func() { _ = resp.Body.Close() }()
	return Status{Name: s.Nombre, Up: resp.StatusCode <= 400, StatusCode: resp.StatusCode}

}

func checkAll(cfg Config) Respuesta {
	resultados := make([]Status, len(cfg.Servicios))
	var wg sync.WaitGroup

	for i, s := range cfg.Servicios {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resultados[i] = Revisar(s)
		}()
	}
	wg.Wait()

	return Respuesta{Respuesta: resultados}
}
