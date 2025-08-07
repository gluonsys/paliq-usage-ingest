package entities

import "time"

type MetricSourceFormatType string

const (
	MetricSourceOTLPFormat  = "otlp"
	MetricSourcePaliqFormat = "paliq"
)

type AggregationScheduleSQSMessage struct {
	CompanyID          int64                  `json:"company_id"`
	MeterGroup         string                 `json:"meter_group"`
	MeterKeys          []ServiceMeterKey      `json:"meter_keys"`
	MetricSourceFormat MetricSourceFormatType `json:"metric_source_format"`
	RequestedAt        int64                  `json:"requested_at"`
	BeginAt            time.Time              `json:"begin_at"`
	EndAt              time.Time              `json:"end_at"`
	Attempt            int                    `json:"attempt"`
}

type AggregatedMetric struct {
	CompanyID          int64             `json:"company_id"`
	BeginAt            time.Time         `json:"begin_at"`
	EndAt              time.Time         `json:"end_at"`
	ExternalCustomerID string            `json:"external_customer_id"`
	MeterGroup         string            `json:"meter_group"`
	MeterKey           string            `json:"meter_key"`
	GroupBy            map[string]string `json:"group_by"`
	AggregateValue     float64           `json:"aggregate_value"`
}

type ServiceMetric struct {
	ServiceUID string `json:"service_uid"`
	MeterKey   string `json:"meter_key"`
}
