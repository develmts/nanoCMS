package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"nano/internal/server"
	"nano/internal/storage"
)

func main() {
	dataRoot := getEnv("DATA_ROOT", "./data")
	port := getEnv("PORT", "8080")

	store := storage.NewCachedStorage(dataRoot)
	srv := server.New(store)

	httpServer := &http.Server{
		Addr:         ":" + port,
		Handler:      srv.Router(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("nano-cache listening on :%s (DATA_ROOT=%s)", port, dataRoot)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
