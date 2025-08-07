package entities

import "time"

type ConsumptionRequest struct {
	FromDate            *time.Time `json:"from"`
	ToDate              *time.Time `json:"to"`
	ExternalCustomerIds []string   `json:"external_customer_ids"`
	ServiceIds          []string   `json:"service_ids"`
	Granularity         *string    `json:"granularity"`
}

type ConsumptionByCustomerResponse struct {
	CustomerConsumptionCosts []*CustomerConsumptionDatedCosts `json:"customer_consumption_costs"`
}
type CustomerConsumptionDatedCosts struct {
	ExternalCustomerID    string                   `json:"external_customer_id"`
	CustomerName          string                   `json:"customer_name"`
	ConsumptionDatedCosts []*ConsumptionDatedCosts `json:"consumption_dated_costs"`
}

type ConsumptionDatedCosts struct {
	FromDate                time.Time                 `json:"from_date"`
	ToDate                  time.Time                 `json:"to_date"`
	TotalCharges            float64                   `json:"total_charges"`
	CurrencyCode            string                    `json:"currency_code"`
	CurrencySymbol          string                    `json:"currency_symbol"`
	ServiceConsumptionCosts []*ServiceConsumptionCost `json:"service_consumption_costs"`
}

type ServiceConsumptionCost struct {
	ServiceName    string  `json:"service_name"`
	ServiceUID     string  `json:"service_uid"`
	CurrencyCode   string  `json:"currency_code"`
	CurrencySymbol string  `json:"currency_symbol"`
	Charges        float64 `json:"charges"`
}

type ConsumptionCustomerPlanCosts struct {
	ExternalCustomerID            string                               `json:"external_customer_id"`
	CustomerName                  string                               `json:"customer_name"`
	ConsumptionCustomerDatedCosts []*ConsumptionCustomerDatedPlanCosts `json:"consumption_customer_dated_costs"`
}

type ConsumptionCustomerDatedPlanCosts struct {
	FromDate             time.Time               `json:"from_date"`
	ToDate               time.Time               `json:"to_date"`
	CustomerPerPlanCosts []*CustomerPerPlanCosts `json:"customer_per_plan_costs,omitempty"`
}

type ConsumptionByServiceResponse struct {
	ServiceConsumptionDatedCosts []*ServiceConsumptionDatedCosts `json:"service_consumption_dated_costs"`
}

type ServiceConsumptionDatedCosts struct {
	FromDate                time.Time                  `json:"from_date"`
	ToDate                  time.Time                  `json:"to_date"`
	TotalCharges            float64                    `json:"total_charges"`
	CurrencyCode            string                     `json:"currency_code"`
	CurrencySymbol          string                     `json:"currency_symbol"`
	ServiceConsumptionCosts []*ServiceConsumptionCosts `json:"service_consumption_costs"`
}

type ServiceConsumptionCosts struct {
	ServiceName          string                 `json:"service_name"`
	ServiceUID           string                 `json:"service_uid"`
	CustomerServiceCosts []*CustomerServiceCost `json:"customer_service_costs"`
}

type CustomerServiceCost struct {
	ExternalCustomerID string  `json:"external_customer_id"`
	CustomerName       string  `json:"customer_name"`
	CurrencyCode       string  `json:"currency_code"`
	CurrencySymbol     string  `json:"currency_symbol"`
	Charges            float64 `json:"charges"`
}

type UsagePatternsResponse struct {
	DatedUsagePatterns []*DatedUsagePatterns `json:"dated_usage_patterns"`
}

type DatedUsagePatterns struct {
	FromDate             time.Time              `json:"from_date"`
	ToDate               time.Time              `json:"to_date"`
	TotalCharges         float64                `json:"total_charges"`
	CurrencyCode         string                 `json:"currency_code"`
	CurrencySymbol       string                 `json:"currency_symbol"`
	ServiceUsagePatterns []*ServiceUsagePattern `json:"service_usage_patterns"`
}

type ServiceUsagePattern struct {
	ServiceName       string             `json:"service_name"`
	ServiceUID        string             `json:"service_uid"`
	Charges           float64            `json:"charges"`
	CurrencyCode      string             `json:"currency_code"`
	CurrencySymbol    string             `json:"currency_symbol"`
	MeterPerPlanCosts []MeterPerPlanCost `json:"meter_usage_costs"`
}

type TotalConsumptionResponse struct {
	TotalCharges      float64            `json:"total_charges"`
	CurrencyCode      string             `json:"currency_code"`
	CurrencySymbol    string             `json:"currency_symbol"`
	MeterPerPlanCosts []MeterPerPlanCost `json:"meter_usage_costs"`
}
