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

func checkHandler(w http.ResponseWriter, r *http.Request) {
	cfn, err := cargarServer("./config.yaml")
	if err != nil {
		http.Error(w, "no pude leer la configuración", http.StatusInternalServerError)
		return
	}

	var res Respuesta
	//var wg sync.WaitGroup

	for i := range cfn.Servicios {
		//wg.Add(1)
		res.Respuesta = append(res.Respuesta, Revisar(cfn.Servicios[i]))
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
	//wg.Wait()
}

func main() {
	cfn, err := cargarServer("./config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	for i := range cfn.Servicios {
		fmt.Println(cfn.Servicios[i])
	}

	//for i in range

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /status", checkHandler)
	log.Println("Esuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
