// Package ingestion contains components for data collection, processing, and storage.
package ingestion

import (
	"encoding/json"
	"net/http"

	"github.com/LokeshBoran/log-ingestion-service/internal/models"
)

// LogSource defines the interface for fetching logs.
type LogSource interface {
	FetchLogs() ([]models.LogRecord, error)
}

// APILogSource fetches logs from a public HTTP API.
type APILogSource struct {
	endpoint string
	client   *http.Client
}

// NewAPILogSource creates a new APILogSource instance.
func NewAPILogSource(endpoint string) *APILogSource {
	return &APILogSource{
		endpoint: endpoint,
		client:   &http.Client{},
	}
}

// FetchLogs retrieves logs from the API endpoint.
// It decodes JSON response into LogRecord slices.
func (s *APILogSource) FetchLogs() ([]models.LogRecord, error) {
	resp, err := s.client.Get(s.endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var logs []models.LogRecord
	if err := json.NewDecoder(resp.Body).Decode(&logs); err != nil {
		return nil, err
	}
	return logs, nil
}
