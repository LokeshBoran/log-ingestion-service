package ingestion

import "github.com/LokeshBoran/log-ingestion-service/internal/models"

// LogProcessor defines the interface for processing logs.
type LogProcessor interface {
	Process([]models.LogRecord) ([]models.LogRecord, error)
}

// SimpleLogProcessor applies basic filtering (e.g., exclude DEBUG logs).
type SimpleLogProcessor struct{}

// Process filters logs based on level.
// Extend this for more complex transformations.
func (p *SimpleLogProcessor) Process(logs []models.LogRecord) ([]models.LogRecord, error) {
	var processed []models.LogRecord
	for _, log := range logs {
		if log.Level != "DEBUG" {
			processed = append(processed, log)
		}
	}
	return processed, nil
}
