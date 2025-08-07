package invoice_workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/client"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

func (w *InvoiceWorkflow) addStripeClient(companyUid uuid.UUID) {
	log.Infof("getting stripe key ...")
	secretName := strings.Join([]string{w.appEnv, integrations, companyUid.String(), "stripe"}, "/")
	secret, err := utils.GetSecret(secretName, w.appRegion)
	if err != nil {
		log.Errorf("error getting secret =%v", err)
		return
	}
	stripeCredentials := entities.StripeCredentials{}
	err = json.Unmarshal([]byte(secret), &stripeCredentials)
	if err != nil {
		log.Errorf("error reading from secret %v, %v", secret, err)
		return
	}
	config := &stripe.BackendConfig{
		MaxNetworkRetries: stripe.Int64(2),
	}
	stripeClient := &client.API{}
	stripeClient.Init(stripeCredentials.AccessToken, &stripe.Backends{
		API:     stripe.GetBackendWithConfig(stripe.APIBackend, config),
		Uploads: stripe.GetBackendWithConfig(stripe.UploadsBackend, config),
	})
	w.StripeClient = stripeClient
}

func (w *InvoiceWorkflow) sendInvoiceToStripe(ctx context.Context, bill *dal.CustomerBill) error {
	if bill.DueDate.Before(time.Now()) {
		log.Errorf("Due date in past. sendInvoiceToStripe company %d, invoice %s email to %v", bill.CompanyID, bill.BillNumber, bill.DueDate)
		return nil
	}
	row, err := w.db.GetExternalAccountId(ctx, dal.GetExternalAccountIdParams{
		CompanyID:  bill.CompanyID,
		AccountUid: bill.AccountUid,
		AppName:    dal.PartnerAppStripe,
	})
	if err != nil {
		return err
	}
	stripeCustomerId := row.SourceAccountUuid
	log.Infof("start sendInvoiceToStripe ...")
	var billDetail entities.BillJsonDBEntity
	err = json.Unmarshal(bill.ServiceBill.Bytes, &billDetail)
	if err != nil {
		log.Errorf("error reading bill.ServiceBill ...%v", err)
		return err
	}

	inv, err := w.createInvoiceOnStripe(bill, stripeCustomerId)
	if err != nil {
		log.Errorf("error sendInvoiceToStripe ...%v", err)
		return err
	}

	for _, service := range billDetail.BilledServices {
		for _, meter := range service.BilledMeters {
			item, err := w.addInvoiceItemOnStripe(inv.ID, bill, stripeCustomerId, service, meter)
			if err != nil {
				log.Errorf("error addInvoiceItem ...%v", err)
				return err
			}
			log.Infof("added invoice item..%v", *item)
		}
	}

	err = w.updateExternalInvoiceStatus(ctx, bill.CompanyID, bill.Uid, dal.PartnerAppStripe, inv.ID, "due")
	if err != nil {
		log.Errorf("error updateSubmitStatus ...%v", err)
		return err
	}
	return err
}

func (w *InvoiceWorkflow) createInvoiceOnStripe(bill *dal.CustomerBill, stripeCustomerId string) (*stripe.Invoice, error) {
	// initialize with defaults
	params := &stripe.InvoiceParams{
		AutoAdvance:      stripe.Bool(true),
		CollectionMethod: stripe.String("send_invoice"),
		Customer:         stripe.String(stripeCustomerId),
		Description:      stripe.String(bill.AccountPlanName.String),
		Currency:         stripe.String(strings.ToLower(bill.BillingCurrencyCode)),
		DueDate:          stripe.Int64(bill.DueDate.Unix()),
	}
	// override default
	//if company.CollectionMethod.String == "auto" {
	//	params.CollectionMethod = stripe.String("charge_automatically")
	//}
	params.AddMetadata("customer_bills_uid", bill.Uid.UUID.String())
	params.AddMetadata("account_uid", bill.AccountUid.String())
	params.AddMetadata("bill_number", bill.BillNumber)
	params.AddMetadata("billing_email", bill.BillingEmail.String)

	inv, err := w.StripeClient.Invoices.New(params)
	if err != nil {
		return nil, err
	}
	log.Infof("created invoice item..%v", *inv)
	return inv, err
}

func (w *InvoiceWorkflow) addInvoiceItemOnStripe(invoiceId string, bill *dal.CustomerBill, stripeCustomerId string, service *entities.ServiceBillDBEntity, meter *entities.MeterBillDBEntity) (*stripe.InvoiceItem, error) {
	description := fmt.Sprintf("%s/%s", service.ServiceName, meter.MeterName)
	params := &stripe.InvoiceItemParams{
		Invoice:     stripe.String(invoiceId),
		Customer:    stripe.String(stripeCustomerId),
		Currency:    stripe.String(strings.ToLower(bill.BillingCurrencyCode)),
		Amount:      stripe.Int64(meter.Charges - meter.Discount),
		Description: stripe.String(description),
		Period: &stripe.InvoiceItemPeriodParams{
			End:   stripe.Int64(bill.EndDate.Unix()),
			Start: stripe.Int64(bill.StartDate.Unix()),
		},
	}
	params.AddMetadata("customer_bills_uid", bill.Uid.UUID.String())
	params.AddMetadata("account_uid", bill.AccountUid.String())
	params.AddMetadata("bill_number", bill.BillNumber)
	params.AddMetadata("billing_email", bill.BillingEmail.String)
	params.AddMetadata("service_uid", service.ServiceUID)

	return w.StripeClient.InvoiceItems.New(params)
}
