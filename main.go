package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	h := health{Status: "ok"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h)
}

func main() {
	cfn, err := cargarServer("./config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	for i := range cfn.Servicios {
		fmt.Println(cfn.Servicios[i])
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	log.Println("Esuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
