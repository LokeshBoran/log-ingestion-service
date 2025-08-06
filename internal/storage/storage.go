package storage

import (
	"context"
	"errors"
)

// Log represents a log entry.
type Log struct {
	ID      string
	Message string
	Level   string
}

// Storage defines the interface for log storage.
type Storage interface {
	SaveLog(ctx context.Context, log Log) error
}

// InMemoryStorage is an in-memory implementation of the Storage interface.
type InMemoryStorage struct {
	logs []Log
}

// NewInMemoryStorage creates a new instance of InMemoryStorage.
func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		logs: []Log{},
	}
}

// SaveLog saves a log entry to the in-memory storage.
func (s *InMemoryStorage) SaveLog(ctx context.Context, log Log) error {
	if log.ID == "" {
		return errors.New("log ID cannot be empty")
	}
	s.logs = append(s.logs, log)
	return nil
}

// GetLogs returns all stored logs.
func (s *InMemoryStorage) GetLogs() []Log {
	return s.logs
}