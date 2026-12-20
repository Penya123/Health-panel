package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type health struct {
	Status string `json:"status"`
}

func healthHandle(w http.ResponseWriter, r *http.Request) {
	h := health{Status: "ok"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h)

}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandle)

	log.Println("Esuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
