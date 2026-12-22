package main

type health struct {
	Status string `json:"status"`
}

type Servicio struct {
	Nombre string `yaml:"nombre"`
	Url    string `yaml:"url"`
}

type Config struct {
	Servicios []Servicio `yaml:"servicios"`
}

type Status struct {
	Name       string `json:"nombre"`
	Up         bool   `json:"Up"`
	StatusCode int    `json:"StatusCode"`
}

type Respuesta struct {
	Respuesta []Status `json:"Respuesta"`
}
