package ingestion

import (
	"time"

	"go.uber.org/zap"
)

// Scheduler defines the interface for scheduling tasks.
type Scheduler interface {
	Start()
	RunIngestion()
}

// IngestionScheduler coordinates log ingestion on a schedule.
type IngestionScheduler struct {
	source   LogSource
	proc     LogProcessor
	storage  LogStorage
	interval time.Duration
	logger   *zap.Logger
}

// NewIngestionScheduler creates a new scheduler instance.
func NewIngestionScheduler(source LogSource, proc LogProcessor, storage LogStorage, interval time.Duration, logger *zap.Logger) *IngestionScheduler {
	return &IngestionScheduler{
		source:   source,
		proc:     proc,
		storage:  storage,
		interval: interval,
		logger:   logger,
	}
}

// Start begins the scheduled ingestion loop.
func (s *IngestionScheduler) Start() {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for range ticker.C {
		s.RunIngestion()
	}
}

// runIngestion performs one cycle of fetch-process-store.
func (s *IngestionScheduler) RunIngestion() {
	logs, err := s.source.FetchLogs()
	if err != nil {
		s.logger.Error("Failed to fetch logs", zap.Error(err))
		return
	}

	processed, err := s.proc.Process(logs)
	if err != nil {
		s.logger.Error("Failed to process logs", zap.Error(err))
		return
	}

	if err := s.storage.Store(processed); err != nil {
		s.logger.Error("Failed to store logs", zap.Error(err))
	} else {
		s.logger.Info("Ingestion cycle completed successfully")
	}
}
