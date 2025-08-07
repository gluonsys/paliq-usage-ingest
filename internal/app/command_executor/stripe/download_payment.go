package stripe

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
	"paliq-usage/internal/pkg/commands"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/paliq_errors"
	"time"
)

// Downloads payment by id for customer
func (ch *CommandsHandler) downloadStripePayment(ctx context.Context, args map[string]string) error {
	account := ctx.Value(commands.CustomerAccountCtxKey).(*dal.Account)
	paymentID := args[commands.ArgPaymentID]
	if paymentID == "" {
		log.Errorf(" payment id not provided.. companyID %d, customer :%s", account.CompanyID, account.Uid)
		return errors.New(paliq_errors.ErrCommandExecutorInvalidArguments)
	}
	invoiceUID := args[commands.ArgInvoiceUID]
	if invoiceUID == "" {
		log.Errorf(" invoice uid not provided.. companyID %d, customer :%s", account.CompanyID, account.Uid)
		return errors.New(paliq_errors.ErrCommandExecutorInvalidArguments)
	}

	billUUID, err := uuid.Parse(invoiceUID)
	if err != nil {
		log.Errorf(" invoice uid not provided in the correct uuid format companyID %d, customer :%s, invoice uid%s", account.CompanyID, account.Uid, invoiceUID)
		return errors.New(paliq_errors.ErrCommandExecutorInvalidArguments)
	}
	chargeParams := &stripe.ChargeParams{}

	charge, err := ch.stripeClient.Charges.Get(paymentID, chargeParams)
	if err != nil {
		log.Errorf(" could not download payment.. companyID %d, customer :%s, paymentID: %s", account.CompanyID, account.Uid.UUID.String(), paymentID)
	}
	paymentMethod := charge.PaymentMethodDetails

	now := time.Now()
	tx, err := ch.pgxConn.Begin(ctx)
	if err != nil {
		log.Errorf(" couldn't create transaction: %v", err)
		return err
	}
	defer tx.Rollback(ctx)
	qtx := ch.db.WithTx(tx)

	err = qtx.InsertPaymentMethod(ctx, dal.InsertPaymentMethodParams{
		CompanyID:            account.CompanyID,
		AccountUid:           account.Uid.UUID,
		ExternalAccountID:    account.ExternalGuid,
		Type:                 sql.NullString{Valid: true, String: string(paymentMethod.Type)},
		PaymentMethodsApp:    dal.PartnerAppStripe,
		PaymentAppCustomerID: sql.NullString{Valid: true, String: charge.Customer.ID},
		PaymentAppMethodID:   sql.NullString{Valid: true, String: charge.PaymentMethod},
		CreatedBy:            int64(1),
		LastUpdatedBy:        int64(1),
	})

	err = qtx.InsertPayment(ctx, dal.InsertPaymentParams{
		CompanyID:            account.CompanyID,
		AccountUid:           account.Uid.UUID,
		InvoiceUid:           uuid.NullUUID{Valid: true, UUID: billUUID},
		PaymentAppRecordID:   sql.NullString{Valid: true, String: paymentID},
		PaymentApp:           dal.PartnerAppStripe,
		PaymentAppCustomerID: sql.NullString{Valid: true, String: charge.Customer.ID},

		TransactionID:   sql.NullString{Valid: true, String: charge.ID},
		TransactionDate: time.Unix(charge.Created, 0),
		PaymentAmount:   charge.Amount,
		PaymentStatus:   dal.NullInvoiceStatus{Valid: true, InvoiceStatus: dal.InvoiceStatusPaid},
		CreatedBy:       1,
		LastUpdatedBy:   1,
		DateCreated:     now,
		DateUpdated:     now,
	})
	if err != nil {
		log.Errorf("InsertPayment companyId %d, customer %v,  paymentID: %s error %v", account.CompanyID, account.Uid, paymentID, err)
		return err
	}
	return tx.Commit(ctx)
}
