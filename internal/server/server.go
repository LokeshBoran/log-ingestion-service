// Package server handles the HTTP API for the service.
// swagger:meta
package server

import (
	"net/http"

	_ "github.com/LokeshBoran/log-ingestion-service/docs" // Generated Swagger docs
	"github.com/LokeshBoran/log-ingestion-service/internal/ingestion"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
)

// Server manages the HTTP server.
type Server struct {
	router    *mux.Router
	logger    *zap.Logger
	scheduler *ingestion.IngestionScheduler // For triggering manual ingestion
}

// NewServer creates a new server instance.
func NewServer(scheduler *ingestion.IngestionScheduler, logger *zap.Logger) *Server {
	s := &Server{
		router:    mux.NewRouter(),
		logger:    logger,
		scheduler: scheduler,
	}
	s.setupRoutes()
	return s
}

// setupRoutes configures API endpoints.
func (s *Server) setupRoutes() {
	// Trigger manual ingestion
	// swagger:route POST /ingest ingest triggerIngestion
	// Triggers a manual log ingestion cycle.
	// Responses:
	//   200: successResponse
	s.router.HandleFunc("/ingest", s.triggerIngestion).Methods("POST")

	// Swagger UI
	s.router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
}

// triggerIngestion handles manual ingestion requests.
func (s *Server) triggerIngestion(w http.ResponseWriter, r *http.Request) {
	go s.scheduler.RunIngestion() // Run in background
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ingestion triggered"))
}

// Start runs the HTTP server on the given port.
func (s *Server) Start(port string) {
	s.logger.Info("Starting server on " + port)
	if err := http.ListenAndServe(port, s.router); err != nil {
		s.logger.Fatal("Server failed", zap.Error(err))
	}
}

// successResponse describes a successful response.
// swagger:response successResponse
type successResponse struct {
	// in:body
	Body struct {
		Message string `json:"message"`
	}
}
