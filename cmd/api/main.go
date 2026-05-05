package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/millenxs/rinha-de-backend-2026-go/internal/app"
	"github.com/millenxs/rinha-de-backend-2026-go/internal/httpapi"
)

func main() {
	resourceDir := getenv("RESOURCE_DIR", "resources")
	addr := getenv("ADDR", ":8080")

	started := time.Now()
	application, err := app.LoadForDev(resourceDir)
	if err != nil {
		log.Fatalf("load app: %v", err)
	}
	log.Printf("loaded %d references in %s", application.Index.Len(), time.Since(started))

	server := &http.Server{
		Addr:              addr,
		Handler:           httpapi.New(application),
		ReadHeaderTimeout: 2 * time.Second,
	}

	log.Printf("listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
