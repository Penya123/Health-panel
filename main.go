package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	h := health{Status: "ok"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h)
}

func checkHandler(cfn Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		res := checker(cfn)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	}
}

func main() {
	cfn, err := cargarConfig("./config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	for i := range cfn.Servicios {
		fmt.Println(cfn.Servicios[i])
	}

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8080"
	}
	direccion := fmt.Sprintf(":%s", puerto)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /status", checkHandler(cfn))
	log.Println("Escuchando en", direccion)
	log.Fatal(http.ListenAndServe(direccion, mux))
}
