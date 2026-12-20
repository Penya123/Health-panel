package main

import (
	"encoding/json"
	"fmt"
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
	cfn, err := cargarServer("./config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	for i := range cfn.Servicios {
		fmt.Println(cfn.Servicios[i])
	}
	//fmt.Printf("%+v\n", cfn)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandle)
	log.Println("Esuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
