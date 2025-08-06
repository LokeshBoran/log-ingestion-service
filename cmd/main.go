// Package main starts the log ingestion service.
package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/LokeshBoran/log-ingestion-service/internal/config"
	"github.com/LokeshBoran/log-ingestion-service/internal/ingestion"
	"github.com/LokeshBoran/log-ingestion-service/internal/server"
	"go.uber.org/zap"
)

func main() {
	// Load config
	cfg, err := config.LoadConfig()
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}

	// Logger
	logger, _ := zap.NewProduction()

	// Components
	source := ingestion.NewAPILogSource(cfg.APIEndpoint)
	processor := &ingestion.SimpleLogProcessor{}
	storage := ingestion.NewS3LogStorage(cfg.S3Bucket, cfg.AWSRegion, cfg.AWSAccessKey, cfg.AWSSecretKey)
	scheduler := ingestion.NewIngestionScheduler(source, processor, storage, cfg.Interval, logger)

	// Start scheduler in background
	go scheduler.Start()

	// Start HTTP server
	srv := server.NewServer(scheduler, logger)
	go srv.Start(cfg.ServerPort)

	// Graceful shutdown
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs
	logger.Info("Shutting down")
}
