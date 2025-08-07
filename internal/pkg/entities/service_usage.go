package entities

import (
	"time"
)

type CustomersServiceUsagesSummaryResponse struct {
	CustomerServiceUsages []*CustomerServiceUsageSummary `json:"customer_usages"`
}

type CustomerServiceUsageSummary struct {
	CustomerName       string    `json:"customer_name"`
	Charges            float64   `json:"charges"`
	Discount           float64   `json:"discount"`
	DiscountPercent    float64   `json:"discount_percent"`
	LastUpdateDate     time.Time `json:"last_update_date"`
	ExternalCustomerID string    `json:"external_customer_id"`
	TotalCostUnit      int64     `json:"-"`
	CurrencyCode       string    `json:"currency_code"`
	CurrencySymbol     string    `json:"currency_symbol"`
}

type CustomerServicesUsagesDetailedResponse struct {
	CustomerName       string                   `json:"customer_name,omitempty"`
	ExternalCustomerID string                   `json:"external_customer_id,omitempty"`
	Charges            float64                  `json:"charges"`
	Discount           float64                  `json:"discount"`
	CreditLeft         float64                  `json:"credit_left"`
	CreditBought       float64                  `json:"credit_bought"`
	Services           []*WindowedServiceUsages `json:"services,omitempty"`
	CurrencyCode       string                   `json:"currency_code"`
	CurrencySymbol     string                   `json:"currency_symbol"`
	CreditExpired      *time.Time               `json:"credit_expired"`
}

type WindowedServiceUsages struct {
	ServiceWindow         TimeWindow                    `json:"service_window"`
	Charges               float64                       `json:"charges"`
	Status                string                        `json:"status"`
	Discount              float64                       `json:"discount"`
	CustomerServiceUsages []*CustomerServiceUsageDetail `json:"customer_service_usages"`
}

type CustomerServiceUsageDetail struct {
	ServiceName     string                    `json:"service_name,omitempty"`
	ServiceSKU      string                    `json:"service_sku,omitempty"`
	PlanName        string                    `json:"plan_name"`
	PlanStartDate   time.Time                 `json:"plan_start_date"`
	PlanEndDate     time.Time                 `json:"plan_end_date"`
	Discount        float64                   `json:"discount"`
	DiscountPercent float64                   `json:"discount_percent"`
	Charges         float64                   `json:"charges"`
	MeterUsageCosts []*CustomerMeterUsageCost `json:"meter_usage_costs"`
}

type TimeWindow struct {
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`
}

type CustomerMeterUsageCost struct {
	MeterName         string             `json:"meter_name"`
	MeterKey          string             `json:"meter_key"`
	UsageQty          float64            `json:"usage_qty"`
	Charges           float64            `json:"charges"`
	Discount          float64            `json:"discount"`
	Allowance         float64            `json:"allowance"`
	GroupedAllowances []GroupedAllowance `json:"grouped_allowances"`
}
