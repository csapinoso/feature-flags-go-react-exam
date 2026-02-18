package main

import (
	"feature-flags-backend/core/application"
	"feature-flags-backend/core/domain"
	"feature-flags-backend/infrastructure/memory"
	handler "feature-flags-backend/interfaces/http"
	"log"
	"net/http"
	"os"
)

func main() {
	repo := memory.NewFlagRepository(seedFlags()...)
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

func seedFlags() []domain.Flag {
	keys := []string{"test", "test2", "test3", "test4", "test5", "test6", "test7", "test8", "test9"}
	flags := make([]domain.Flag, 0, len(keys))
	for i, key := range keys {
		f, _ := domain.NewFlag(key, i%2 == 0)
		flags = append(flags, f)
	}
	return flags
}
