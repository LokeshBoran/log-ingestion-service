package main

import (
    "log"
    "net/http"
    "log-ingestion-service/internal/ingestion"
    "log-ingestion-service/internal/storage"
)

func main() {
    // Initialize configurations
    // For example, load environment variables or configuration files

    // Set up log ingestion
    ingestionService := ingestion.NewService()

    // Set up storage
    storageService := storage.NewService()

    // Start HTTP server
    http.HandleFunc("/ingest", ingestionService.HandleIngest)
    log.Println("Starting server on :8080")
    if err := http.ListenAndServe(":8080", nil); err != nil {
        log.Fatalf("Could not start server: %s\n", err)
    }
}