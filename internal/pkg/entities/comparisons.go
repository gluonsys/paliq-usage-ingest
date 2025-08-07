package entities

import "time"

type CustomersPlanComparisonsRequest struct {
	From               *time.Time `json:"from,omitempty"`
	To                 *time.Time `json:"to,omitempty"`
	ExternalCustomerID *string    `json:"external_customer_id,omitempty"`
	PlanIds            []string   `json:"plan_ids,omitempty"`
	ServiceID          *string    `json:"service_id,omitempty"`
}

type CustomersPlanComparisonsResponse struct {
	CustomersPlansComparisons []*CustomersPlansComparisons `json:"customers_plans_comparisons"`
}

type CustomersPlansComparisons struct {
	PlanName        string              `json:"plan_name"`
	PlanID          string              `json:"plan_id"`
	PlanDescription string              `json:"plan_description"`
	CurrencyCode    string              `json:"currency_code"`
	CurrencySymbol  string              `json:"currency_symbol"`
	Charges         float64             `json:"charges"`
	ChargesCents    int64               `json:"-"`
	MeterCosts      []*MeterPerPlanCost `json:"meter_costs"`
}
