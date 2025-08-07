package entities

import (
	"database/sql"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"time"
)

type BillSummaryRestResponseEntity struct {
	ExternalCustomerID string                           `json:"external_customer_id,omitempty"`
	CustomerName       string                           `json:"customer_name,omitempty"`
	UID                string                           `json:"uid"`
	BillNumber         string                           `json:"bill_number"`
	Status             string                           `json:"status"`
	BillingDate        time.Time                        `json:"billing_date"`
	DueDate            time.Time                        `json:"due_date"`
	StartAt            time.Time                        `json:"start_at"`
	EndAt              time.Time                        `json:"end_at"`
	Charges            float64                          `json:"charges"`
	Credits            float64                          `json:"credits"`
	SubTotal           float64                          `json:"sub_total"`
	Total              float64                          `json:"total"`
	Discount           float64                          `json:"discount"`
	Tax                float64                          `json:"tax"`
	CurrencyCode       string                           `json:"currency_code"`
	CurrencySymbol     string                           `json:"currency_symbol"`
	PlanType           string                           `json:"plan_type"`
	BilledServices     []*ServiceBillRestResponseEntity `json:"billed_services,omitempty"`
}

// BillDetailRestResponseEntity used for rest api response.
type BillDetailRestResponseEntity struct {
	CompanyName        string                            `json:"company_name"`
	CompanyAddress     Address                           `json:"company_address"`
	CustomerAddress    Address                           `json:"client_address"`
	ExternalCustomerID string                            `json:"external_customer_id"`
	CustomerName       string                            `json:"customer_name"`
	UID                *string                           `json:"uid"`
	BillNumber         *string                           `json:"bill_number"`
	BillingEmail       string                            `json:"billing_email"`
	Status             *string                           `json:"status"`
	BillingDate        *time.Time                        `json:"billing_date"`
	DueDate            time.Time                         `json:"due_date"`
	StartAt            time.Time                         `json:"start_at"`
	EndAt              time.Time                         `json:"end_at"`
	Charges            float64                           `json:"charges"`
	Credits            float64                           `json:"credits"`
	SubTotal           float64                           `json:"sub_total"`
	Prepaid            float64                           `json:"prepaid"`
	Total              float64                           `json:"total"`
	Discount           float64                           `json:"discount"`
	DiscountPercent    float64                           `json:"discount_percent"`
	SalesTaxPercent    float64                           `json:"sales_tax_percent"`
	Tax                float64                           `json:"tax"`
	PdfURL             string                            `json:"pdf_url,omitempty"`
	BilledServices     []*ServiceBillRestResponseEntity  `json:"billed_services,omitempty"`
	AppliedCredits     []CreditAppliedRestResponseEntity `json:"applied_credits"`
	PlanName           *string                           `json:"plan_name"`
	PlanID             string                            `json:"plan_id"`
	CurrencyCode       string                            `json:"currency_code"`
	CurrencySymbol     string                            `json:"currency_symbol"`
}

type ServiceBillRestResponseEntity struct {
	ServiceName  string                         `json:"service_name"`
	ServiceUID   string                         `json:"service_uid"`
	Charges      float64                        `json:"charges"`
	Discount     float64                        `json:"discount"`
	BilledMeters []*MeterBillRestResponseEntity `json:"billed_meters"`
}

type MeterBillRestResponseEntity struct {
	MeterName  string  `json:"meter_name"`
	MeterUsage float64 `json:"meter_usage"`
	Charges    float64 `json:"charges"`
	Discount   float64 `json:"discount"`
}

type CreditAppliedRestResponseEntity struct {
	Amount     float64 `json:"amount"`
	CreditName string  `json:"credit_name"`
	CreditId   int64   `json:"credit_id"`
}

// CustomerBill This is the object that is used to create the viewable bill that gets sent to the
// customer in an email or saved as a pdf. This is separate from the above rest objects
// to make sure it's accurate by directly using the BillJsonDBEntity which has all charges
// stored as cents (int64).
type CustomerBill struct {
	CompanyName        string           `json:"company_name"`
	CompanyAddress     Address          `json:"company_address"`
	CompanyEmail       string           `json:"company_email"`
	CompanyPhone       string           `json:"company_phone"`
	ExternalCustomerID string           `json:"external_customer_id"`
	CustomerName       string           `json:"customer_name"`
	CustomerAddress    Address          `json:"customer_address"`
	UID                string           `json:"uid"`
	BillNumber         string           `json:"bill_number"`
	BillingEmail       string           `json:"billing_email"`
	Status             string           `json:"status"`
	BillingDate        time.Time        `json:"billing_date"`
	DueDate            time.Time        `json:"due_date"`
	StartAt            time.Time        `json:"start_at"`
	EndAt              time.Time        `json:"end_at"`
	Charges            int64            `json:"charges"`
	Credits            int64            `json:"credits"`
	SubTotal           int64            `json:"sub_total"`
	Total              int64            `json:"total"`
	Discount           int64            `json:"discount"`
	DiscountPercent    float64          `json:"discount_percent"`
	SalesTaxPercent    float64          `json:"sales_tax_percent"`
	Tax                int64            `json:"tax"`
	BillDetail         BillJsonDBEntity `json:"bill_detail"`
}

// We keep money in the smallest denominations in the database - cents or pennies or whatever
// for accuracy and for ease of handling changes in accuracy.

type BillJsonDBEntity struct {
	StartAt         time.Time               `json:"start_at"`
	EndAt           time.Time               `json:"end_at"`
	Charges         int64                   `json:"charges"`
	Credits         []CreditAppliedDBEntity `json:"credits"`
	SubTotal        int64                   `json:"sub_total"`
	Total           int64                   `json:"total"`
	Discount        int64                   `json:"discount"`
	Tax             int64                   `json:"tax"`
	SalesTaxPercent float64                 `json:"sales_tax_percent"`
	PercentDiscount float64                 `json:"percent_discount"`
	BilledServices  []*ServiceBillDBEntity  `json:"billed_services"`
}

type ServiceBillDBEntity struct {
	ServiceName  string               `json:"service_name"`
	ServiceUID   string               `json:"service_uid"`
	Charges      int64                `json:"charges"`
	Discount     int64                `json:"discount"`
	BilledMeters []*MeterBillDBEntity `json:"billed_meters"`
}

type MeterBillDBEntity struct {
	MeterName         string             `json:"meter_name"`
	MeterUsage        float64            `json:"meter_usage"`
	Charges           int64              `json:"charges"`
	Discount          int64              `json:"discount"`
	Allowance         float64            `json:"allowance"`
	GroupedAllowances []GroupedAllowance `json:"groupedAllowances"`
}

type CreditAppliedDBEntity struct {
	Amount     int64  `json:"amount"`
	CreditName string `json:"credit_name"`
	CreditId   int64  `json:"credit_id"`
}

type GetBillingScheduleResponse struct {
	BillingScheduleStatus string      `json:"billing_schedule_status"`
	BillingSchedule       interface{} `json:"billing_schedule"`
}

type BillPDFFileS3URLResponse struct {
	URL string `json:"download_uri"`
}

type SetBillingScheduleRequest struct {
	PaymentPartnerApp       *string `json:"payment_partner_app"`
	PrePaymentTransactionID *string `json:"pre_payment_transaction_id"`
}

type CreditUsedDate struct {
	Amount   int64     `json:"amount"`
	UsedDate time.Time `json:"used_date"`
}

type CustomerAccountPlan struct {
	CompanyID             int64           `json:"company_id"`
	AccountUid            uuid.UUID       `json:"account_uid"`
	ExternalGuid          sql.NullString  `json:"external_guid"`
	Name                  string          `json:"name"`
	PlanID                uuid.UUID       `json:"plan_id"`
	AccountPlanUid        uuid.NullUUID   `json:"account_plan_uid"`
	Status                string          `json:"status"`
	PlanType              string          `json:"plan_type"`
	Currency              string          `json:"currency"`
	PlanJson              pgtype.JSONB    `json:"plan_json"`
	Salesorder            sql.NullString  `json:"salesorder"`
	PaymentTerms          string          `json:"payment_terms"`
	StartDate             time.Time       `json:"start_date"`
	EndDate               time.Time       `json:"end_date"`
	BillingCurrency       string          `json:"billing_currency"`
	SalesTaxPercent       pgtype.Numeric  `json:"sales_tax_percent"`
	DiscountPercent       pgtype.Numeric  `json:"discount_percent"`
	BillingDurationMonths sql.NullInt32   `json:"billing_duration_months"`
	BillingCycleMonths    sql.NullInt32   `json:"billing_cycle_months"`
	FixedCharge           sql.NullFloat64 `json:"fixed_charge"`
	CreditRollover        sql.NullBool    `json:"credit_rollover"`
}
