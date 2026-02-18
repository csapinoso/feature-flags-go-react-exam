package main

import (
	"feature-flags-backend/core/application"
	handler "feature-flags-backend/handler/http"
	"feature-flags-backend/infrastructure/memory"
	"log"
	"net/http"
	"os"
)

func main() {
	repo := memory.NewFlagRepository()
	service := application.NewFlagService(repo)

	mux := http.NewServeMux()
	handler.NewFlagHandler(service).Register(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("backend listening on :%s", port)
	if err := http.ListenAndServe(":"+port, handler.CORSMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
