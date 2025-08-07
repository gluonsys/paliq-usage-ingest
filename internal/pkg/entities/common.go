package entities

import (
	"database/sql"
	"github.com/google/uuid"
	"time"
)

type MetricRecord struct {
	Time               time.Time              `json:"timestamp,omitempty"`
	ID                 int64                  `json:"id,omitempty"`
	EventID            *string                `json:"event_id,omitempty"`
	CompanyID          *int64                 `json:"company_id,omitempty"`
	ExternalCustomerID *string                `json:"external_customer_id,omitempty"`
	MeterGroup         *string                `json:"meter_group,omitempty"`
	MeterKey           *string                `json:"meter_key,omitempty"`
	Attributes         map[string]interface{} `json:"attributes,omitempty"`
}

type TypedJob struct {
	CompanyID        int64         `dynamodbav:"CID"`
	TypedJobID       string        `dynamodbav:"TypedJobID"`
	CreatedAt        int64         `dynamodbav:"CA"`
	UpdatedAt        int64         `dynamodbav:"UA"`
	Status           string        `dynamodbav:"Status"`
	ExpiresAt        int64         `dynamodbav:"EA"`
	DetailedStatus   *StatusDetail `dynamodbav:"SD,omitempty"`
	Owner            string        `dynamodbav:"OWNR"`
	IngestCSVColumns []string      `dynamodbav:"CSV,omitempty"`
	BeginAt          *time.Time    `dynamodbav:"BEGIN_AT,omitempty"`
	EndAt            *time.Time    `dynamodbav:"END_AT,omitempty"`
}

type StatusDetail struct {
	LocationMap map[string]map[string]string `dynamodbav:"LMAP"`
}

type TypedDef struct {
	Name  string      `json:"name"`
	Type  string      `json:"type,omitempty"`
	Value interface{} `json:"value,omitempty"`
}

type ServiceMeterKey struct {
	Uid         string   `json:"uid"`
	MeterGroup  string   `json:"meter_group"`
	MeterKey    string   `json:"meter_key"`
	Status      string   `json:"status"`
	Aggregation string   `json:"aggregation"`
	AggregateOn string   `json:"aggregate_on"`
	GroupBy     []string `json:"group_by,omitempty"`
}

type BillingScheduleSQSMessage struct {
	ScheduleProcessed      time.Time      `json:"schedule_processed"`
	LastReconciled         time.Time      `json:"last_reconciled"`
	IsFinalReconciliation  bool           `json:"is_final_reconciliation"`
	BillingSequence        *int32         `json:"billing_sequence,omitempty"`
	BillingScheduleUID     *string        `json:"billing_schedule_uid"`
	ScheduleType           string         `json:"schedule_type" default:"billingScheduleAdhoc"`
	BillingStartDate       time.Time      `json:"billing_start_date"`
	BillingEndDate         time.Time      `json:"billing_end_date"`
	CustomerPlanID         uuid.UUID      `json:"customer_plan_id,omitempty"`
	PricingPlanID          uuid.UUID      `json:"pricing_plan_id"`
	CustomerID             uuid.UUID      `json:"customer_id"`
	ExternalCustomerID     string         `json:"external_customer_id,omitempty"`
	CompanyID              *int64         `json:"company_id,omitempty"`
	PlanType               string         `json:"plan_type"`
	PaymentTransactionInfo sql.NullString `json:"payment_transaction_info"`
}

type InvoiceWorkflowScheduleSQSMessage struct {
	CompanyID                   int64     `json:"company_id,omitempty"`
	CompanyUID                  uuid.UUID `json:"uid,omitempty"`
	InvoiceEmailAddress         string    `json:"email_address,omitempty"`
	InvoiceEmailName            string    `json:"email_name,omitempty"`
	InvoiceSendDueEmail         bool      `json:"invoice_send_due_email,omitempty"`
	InvoiceAutoApproveDays      int32     `json:"invoice_auto_approve_days,omitempty"`
	InvoiceSendDueEmailDays     int32     `json:"invoice_send_due_email_days,omitempty"`
	InvoiceSendOverdueEmailDays int32     `json:"invoice_send_overdue_email_days,omitempty"`
}

type CustomerPerPlanCosts struct {
	PlanID              string                `json:"plan_id,omitempty"`
	PlanName            string                `json:"plan_name"`
	CurrencyCode        string                `json:"currency_code"`
	CurrencySymbol      string                `json:"currency_symbol"`
	ServicePerPlanCosts []*ServicePerPlanCost `json:"service_per_plan_costs,omitempty"`
}

type ServicePerPlanCost struct {
	ServiceName  string              `json:"service_name"`
	ServiceUID   string              `json:"service_uid"`
	Charges      float64             `json:"charges"`
	ChargesCents int64               `json:"-"`
	MeterCosts   []*MeterPerPlanCost `json:"meter_costs"`
}

type MeterPerPlanCost struct {
	PricingType string                           `json:"pricing_type"`
	MeterName   string                           `json:"meter_name"`
	MeterUsage  float64                          `json:"meter_usage"`
	Charges     float64                          `json:"charges"`
	Allowances  []GroupedAllowance               `json:"allowances"`
	CostBreakup []MeterPerPlanCostBreakupElement `json:"cost_breakup,omitempty"`
}

type MeterPerPlanCostBreakupElement struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	MeterUsage  float64 `json:"meter_usage"`
	Charges     float64 `json:"charges"`
}

type Header struct {
	Header string `json:"header"`
	Value  string `json:"value"`
}
