package entities

import (
	"time"
)

type CreateMeterScheduleSQSMessage struct {
	CompanyID       int64     `json:"company_id"`
	CheckEventAfter time.Time `json:"check_event_after"`
}

type MeterGroupBy struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type Meter struct {
	CompanyID   int64          `json:"company_id"`
	MeterGroup  string         `json:"meter_group"`
	MeterKey    string         `json:"meter_key"`
	Aggregation string         `json:"aggregation"`
	AggregateOn string         `json:"aggregate_on"`
	GroupBy     []MeterGroupBy `json:"group_by"`
	IsOtlp      bool           `json:"is_otlp"`
}
