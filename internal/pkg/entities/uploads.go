package entities

import "time"

type PutMetricsRequest struct {
	JobID       string          `json:"job_id,omitempty"`
	RequestType string          `json:"request_type,omitempty"`
	Metrics     []*MetricRecord `json:"metrics,omitempty"`
}

type UploadMetricsRequest struct {
	UserID   string `json:"-"`
	MetricID string `json:"metric_id,omitempty"`
	FileType string `json:"file_type"`
}

type GenerateUploadFileS3URLResponse struct {
	JobID   string   `json:"job_id"`
	URL     string   `json:"upload_uri"`
	Headers []Header `json:"upload_headers"`
}

type UploadJobStatuses struct {
	JobStatuses []UploadJobStatus `json:"job_statuses"`
}

type UploadJobStatus struct {
	File        string     `json:"file,omitempty"`
	JobID       string     `json:"job_id,omitempty"`
	StartAt     *time.Time `json:"start_at,omitempty"`
	EndAt       *time.Time `json:"ended_at,omitempty"`
	LastUpdated time.Time  `json:"last_updated"`
	Status      string     `json:"status,omitempty"`
}
