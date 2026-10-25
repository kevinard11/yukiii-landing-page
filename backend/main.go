package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"message": "Backend Go berjalan",
		})
	})

	log.Println("Backend berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
