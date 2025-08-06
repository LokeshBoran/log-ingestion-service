package pkg

type LogRequest struct {
    Source      string `json:"source"`
    LogMessage  string `json:"log_message"`
    Timestamp   string `json:"timestamp"`
}

type LogResponse struct {
    Status  string `json:"status"`
    Message string `json:"message"`
}

type API interface {
    IngestLog(req LogRequest) (LogResponse, error)
}