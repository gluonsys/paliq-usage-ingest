package entities

import (
	"github.com/google/uuid"
	"time"
)

const (
	ExternalEventTypeBillAvailable    = "ExternalEventTypeBillAvailable"
	ExternalEventMetricPostProcessing = "ExternalEventMetricPostProcessing"
)

type MetricPostProcessingEvent struct {
	ProcessingStatus string   `json:"processing_status"`
	CompanyID        int64    `json:"company_id,omitempty"`
	JobID            string   `json:"job_id,omitempty"`
	Events           []string `json:"event_ids,omitempty"`
}

type ExternalCommunicationEvent struct {
	EventType    string      `json:"event_type,omitempty"`
	EventContent interface{} `json:"event_content,omitempty"`
}

type BillAvailableEvent struct {
	CompanyID          int64            `json:"company_id,omitempty"`
	CustomerUID        uuid.UUID        `json:"customer_uid,omitempty"`
	ExternalCustomerID string           `json:"external_customer_id,omitempty"`
	EventTime          time.Time        `json:"event_time"`
	BillUID            uuid.UUID        `json:"bill_uid,omitempty"`
	CreditsApplied     float64          `json:"credits_applied,omitempty"`
	Detail             BillJsonDBEntity `json:"detail"`
}
