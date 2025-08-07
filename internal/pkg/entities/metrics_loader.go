package entities

type MetricPostProcessingMessageGroups struct {
	MessageGroups []MetricPostProcessingMessageGroup `json:"message_groups,omitempty"`
}

type MetricPostProcessingMessageGroup struct {
	ProcessingStatus string              `json:"processing_status"`
	CompanyID        int64               `json:"company_id,omitempty"`
	JobEventIds      map[string][]string `json:"job_event_ids,omitempty"`
}
