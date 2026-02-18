package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()

	// Health check (implemented)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// TODO: GET /api/flags  -> list all flags
	// TODO: GET /api/flags/:key -> get one flag or 404
	// TODO: POST /api/flags -> body { key, enabled }; create flag, return 201; 409 if key exists
	// TODO: PATCH /api/flags/:key -> body { enabled }; update flag, return 200 or 404
	// Store flags in memory (e.g. var flags []Flag with type Flag struct { Key string; Enabled bool })
	// TODO: Add CORS middleware so frontend (e.g. http://localhost:5173) can call the API

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("backend listening on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
