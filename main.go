package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
)

//go:embed templates/index.html
var archivos embed.FS
var plantilla = template.Must(template.ParseFS(archivos, "templates/index.html"))

func healthHandler(w http.ResponseWriter, r *http.Request) {
	h := health{Status: "ok"}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(h); err != nil {
		log.Println("error al códificar /health:", err)
	}
}

func checkHandler(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		res := checkAll(cfg)

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(res); err != nil {
			log.Println("error al códificar /health:", err)
		}
	}
}

func TemplateHandler(cfg Config, plantilla *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res := checkAll(cfg)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := plantilla.Execute(w, res.Respuesta); err != nil {
			log.Println("error al renderizar:", err)
			http.Error(w, "error al renderizar", http.StatusInternalServerError)
		}
	}
}

func main() {
	// Cargar configuración
	ruta := os.Getenv("CONFIG_PATH")
	if ruta == "" {
		ruta = "./config.yaml"
	}

	cfn, err := cargarConfig(ruta)
	if err != nil {
		log.Fatal(err)
	}
	for i := range cfn.Servicios {
		fmt.Println(cfn.Servicios[i])
	}

	// Cargar puerto
	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8080"
	}
	direccion := fmt.Sprintf(":%s", puerto)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /status", checkHandler(cfn))
	mux.HandleFunc("GET /{$}", TemplateHandler(cfn, plantilla))
	log.Println("Escuchando en", direccion)
	log.Fatal(http.ListenAndServe(direccion, mux))
}
