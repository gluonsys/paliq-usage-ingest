package webhooks_api

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/webhook"
	"io"
	"net/http"
	"paliq-usage/internal/pkg/dal"
	"time"
)

type AppData struct {
	WebhookSecret string `json:"webhook_secret"`
}

func (wh *WebhookHandler) handleStripeWebhook(writer http.ResponseWriter, request *http.Request) {
	companyID := chi.URLParam(request, companyUIDParam)
	companyUID, err := uuid.Parse(companyID)
	if err != nil {
		log.Errorf(" uuid.Parse company: %v error: %v", companyID, err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	ctx := request.Context()
	app, err := wh.db.GetCompanyConnectedAppByUid(ctx, dal.GetCompanyConnectedAppByUidParams{
		Uid: uuid.NullUUID{
			UUID:  companyUID,
			Valid: true,
		},
		AppName: "stripe",
	})
	var appData AppData
	if err := json.Unmarshal(app.AppData.Bytes, &appData); err != nil {
		log.Errorf("️Error while get webhook secters %v\n", err.Error())
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	const MaxBodyBytes = int64(65536)
	request.Body = http.MaxBytesReader(writer, request.Body, MaxBodyBytes)
	payload, err := io.ReadAll(request.Body)
	if err != nil {
		log.Errorf("Error reading request body: %v\n", err)
		writer.WriteHeader(http.StatusServiceUnavailable)
		return
	}

	event := stripe.Event{}

	if err := json.Unmarshal(payload, &event); err != nil {
		log.Errorf("️Webhook error while parsing basic request. %v\n", err.Error())
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	signatureHeader := request.Header.Get("Stripe-Signature")
	event, err = webhook.ConstructEvent(payload, signatureHeader, appData.WebhookSecret)
	if err != nil {
		log.Errorf("Webhook signature verification failed. %v\n", err)
		writer.WriteHeader(http.StatusBadRequest) // Return a 400 error on a bad signature
		return
	}
	switch event.Type {
	case "charge.succeeded":
		var charge stripe.Charge
		err := json.Unmarshal(event.Data.Raw, &charge)
		if err != nil {
			log.Errorf("Error parsing webhook JSON: %v\n", err)
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		wh.handleChargeSucceeded(ctx, app.CompanyID, charge)
	default:
		log.Errorf("Unhandled event type: %s\n", event.Type)
	}

	writer.WriteHeader(http.StatusOK)
}

func (wh *WebhookHandler) handleChargeSucceeded(ctx context.Context, companyID int64, charge stripe.Charge) error {
	bill, err := wh.db.GetCustomerBillForExternalInvoiceId(ctx, dal.GetCustomerBillForExternalInvoiceIdParams{
		CompanyID: companyID,
		ExternalInvoiceApp: dal.NullPartnerApp{
			PartnerApp: dal.PartnerAppStripe,
			Valid:      true,
		},
		ExternalInvoiceID: sql.NullString{
			String: charge.Invoice.ID,
			Valid:  true,
		},
	})
	if err != nil {
		log.Errorf("GetCustomerBillForExternalInvoiceId companyId %d, invoiceId %v, error %v", companyID, charge.Invoice.ID, err)
		return err
	}
	now := time.Now()
	err = wh.db.InsertPayment(ctx, dal.InsertPaymentParams{
		CompanyID:       companyID,
		AccountUid:      bill.AccountUid,
		InvoiceUid:      uuid.NullUUID{Valid: true, UUID: bill.Uid.UUID},
		PaymentMethod:   "stripe",
		TransactionID:   charge.ID,
		TransactionDate: time.Unix(charge.Created, 0),
		PaymentAmount:   charge.Amount,
		PaymentStatus:   "paid",
		CreatedBy:       1,
		LastUpdatedBy:   1,
		DateCreated:     now,
		DateUpdated:     now,
	})
	if err != nil {
		log.Errorf("InsertPayment companyId %d, invoiceId %v, error %v", companyID, charge.Invoice.ID, err)
		return err
	}
	return nil
}
