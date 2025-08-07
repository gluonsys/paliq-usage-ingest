package entities

import (
	"encoding/json"
	"github.com/Rhymond/go-money"
	"github.com/google/uuid"
)

type PricingPlan struct {
	PlanID          string
	CurrencyCode    string
	Status          string
	PlanName        string
	PlanDescription string
}
type GroupedAllowance struct {
	Value float64 `json:"value,omitempty"`
	Group string  `json:"group,omitempty"`
}
type PlanPricing struct {
	ServiceUID    uuid.UUID      `json:"service_uid"`
	MetersPricing []MeterPricing `json:"meters_pricing"`
}

type MeterPricing struct {
	MetricKey  string  `json:"metric_key"`
	MetricName string  `json:"metric_name"`
	Pricing    Pricing `json:"pricing"`
}

type Pricing struct {
	Type    string      `json:"type"`
	Details interface{} `json:"details"`
	Overage Overage     `json:"overage"`
}

type Usage struct {
	UnitPrice         float64            `json:"unit_price"`
	PricingUnit       int                `json:"pricing_unit"`
	DiscountPercent   float64            `json:"discount_percent"`
	ConditionalPrices []ConditionalPrice `json:"conditional_prices"`
	Allowance         string             `json:"allowance"`
	Uom               string             `json:"uom"`
}

// Fixed TODO billing frequency per month, year etc?
type Fixed struct {
	BasePrice         float64            `json:"base_price"`
	DiscountPercent   float64            `json:"discount_percent"`
	BillingFrequency  int                `json:"billing_frequency"`
	ConditionalPrices []ConditionalPrice `json:"conditional_prices"`
	Allowance         string             `json:"allowance"`
	Uom               string             `json:"uom"`
}

type Tiers struct {
	Levels    []TierLevel `json:"levels"`
	Allowance string      `json:"allowance"`
	Uom       string      `json:"uom"`
}

type Overage struct {
	UnitPrice         float64            `json:"unit_price"`
	DiscountPercent   float64            `json:"discount_percent"`
	NumUnits          float64            `json:"num_units"`
	ConditionalPrices []ConditionalPrice `json:"conditional_prices"`
}

type TierLevel struct {
	Name              string             `json:"name"`
	UnitPrice         float64            `json:"unit_price"`
	NumUnits          float64            `json:"num_units"`
	Start             float64            `json:"start"`
	End               float64            `json:"end"`
	DiscountPercent   float64            `json:"discount_percent"`
	ConditionalPrices []ConditionalPrice `json:"conditional_prices"`
}

type UsageCostBreakup struct {
	PricingType              string                    `json:"pricing_type"`
	UsageCostBreakupElements []UsageCostBreakupElement `json:"usage_cost_breakup_elements"`
}

type UsageCostBreakupElement struct {
	Name         string             `json:"name" :"name"`
	Description  string             `json:"description"`
	Usage        float64            `json:"usage" :"usage"`
	Allowances   []GroupedAllowance `json:"allowances"`
	Cost         money.Money        `json:"cost" :"cost"`
	PostDiscount money.Money        `json:"post_discount" :"discount"`
}

type ConditionalPrice struct {
	Condition       string
	UnitPrice       float64
	DiscountPercent float64
}

func GetPricingDetailUsageObj(meterPricing MeterPricing) (Usage, error) {
	var usage Usage
	if s, err := json.Marshal(meterPricing.Pricing.Details); err == nil {
		err = json.Unmarshal(s, &usage)
		return usage, err
	} else {
		return Usage{}, err
	}
}

func GetPricingDetailFixedObj(meterPricing MeterPricing) (Fixed, error) {
	var fixed Fixed
	if s, err := json.Marshal(meterPricing.Pricing.Details); err == nil {
		err = json.Unmarshal(s, &fixed)
		return fixed, err
	} else {
		return Fixed{}, err
	}
}

func GetPricingDetailVolumesObj(meterPricing MeterPricing) (Tiers, error) {
	var tiers Tiers
	if s, err := json.Marshal(meterPricing.Pricing.Details); err == nil {
		err = json.Unmarshal(s, &tiers)
		return tiers, err
	} else {
		return tiers, err
	}
}

func GetPricingDetailTiersObj(meterPricing MeterPricing) (Tiers, error) {
	var tiers Tiers
	if s, err := json.Marshal(meterPricing.Pricing.Details); err == nil {
		err = json.Unmarshal(s, &tiers)
		return tiers, err
	} else {
		return tiers, err
	}
}
