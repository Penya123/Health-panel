package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Servicio struct {
	Nombre string `yaml:"nombre"`
	Url    string `yaml:"url"`
}

type Config struct {
	Servicios []Servicio `yaml:"servicios"`
}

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
