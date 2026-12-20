package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Servicio struct {
	Nombre string `yaml:"nombre"`
	Puerto string `yaml:"puerto"`
}

type Server struct {
	Servicios []Servicio `yaml:"servicios"`
}

func cargarServer(ruta string) (Server, error) {
	var s Server

	data, err := os.ReadFile(ruta)
	if err != nil {
		return s, fmt.Errorf("No se pudo leer %s. %w", ruta, err)
	}

	if err := yaml.Unmarshal(data, &s); err != nil {
		return s, fmt.Errorf("Ubo un error al leer el yaml. %w", err)
	}

	return s, nil
}
