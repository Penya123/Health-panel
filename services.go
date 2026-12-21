package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

func cargarServer(ruta string) (Config, error) {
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

func Revisar(s Servicio) Resultado {
	cliente := &http.Client{Timeout: 3 * time.Second}

	resp, err := cliente.Get(s.Url)
	if err != nil {
		fmt.Println("Caido: ", err)
		return Resultado{Name: s.Nombre, Up: false, StatusCode: 0}
	}

	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return Resultado{Name: s.Nombre, Up: false, StatusCode: resp.StatusCode}
	}
	return Resultado{Name: s.Nombre, Up: true, StatusCode: resp.StatusCode}

}
