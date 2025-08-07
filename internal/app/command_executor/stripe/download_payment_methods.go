package stripe

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"paliq-usage/internal/pkg/commands"
	"paliq-usage/internal/pkg/dal"
	"strconv"

	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
)

func (ch *CommandsHandler) downloadStripePaymentMethods(ctx context.Context, args map[string]string) error {
	account := ctx.Value(commands.CustomerAccountCtxKey).(*dal.Account)
	params := &stripe.PaymentMethodListParams{}
	params.Filters.AddFilter("limit", "", strconv.Itoa(pageSize))

	pIter := ch.stripeClient.PaymentMethods.List(params)
	tx, err := ch.pgxConn.Begin(ctx)
	if err != nil {
		log.Errorf(" couldn't create transaction: %v", err)
		return err
	}
	defer tx.Rollback(ctx)
	qtx := ch.db.WithTx(tx)
	for pIter.Next() { // Payment Methods should all be adjustable within the page size of 500. If in future it exceeds
		// which is highly unlikely, we can add a loop like in the download_payments_to_staging.go.
		paymentMethod := pIter.PaymentMethod()
		paymentMethodParams := stripeToPaliqPaymentMethod(account.CompanyID, account.Uid.UUID, account.ExternalGuid.String, *paymentMethod)
		log.Infof("account: %s Stripe paymentMethod ID :%s, %s", account.Uid.UUID.String(), paymentMethod.ID, paymentMethod.Type)

		log.Infof("updateUsage: Began transaction")
		qtx.InsertPaymentMethod(ctx, paymentMethodParams)
		if paymentMethod.Type != stripe.PaymentMethodTypeCard {
			log.Errorf(" Unsupported stripe payment method type  for company:%d customer:%s but we are still storing it in payment methods and its still usable.. %s", account.CompanyID, account.Uid, paymentMethod.Type)
		} else { // Insert card info as well - with only the last 4 digits.

		}
		log.Infof("account: %s Paliq paymentMethod name: %s, type:%s", account.Uid.UUID.String(), paymentMethodParams.Name, paymentMethodParams.Type.String)
	}

	return tx.Commit(ctx)
}

func stripeToPaliqPaymentMethod(companyID int64, customerUID uuid.UUID, externalCustomerID string, sPaymentMethod stripe.PaymentMethod) dal.InsertPaymentMethodParams {
	return dal.InsertPaymentMethodParams{
		CompanyID:            companyID,
		AccountUid:           customerUID,
		ExternalAccountID:    sql.NullString{Valid: true, String: externalCustomerID},
		CreatedBy:            companyID,
		LastUpdatedBy:        companyID,
		Name:                 string(sPaymentMethod.Type) + sPaymentMethod.ID,
		Type:                 sql.NullString{Valid: true, String: string(sPaymentMethod.Type)},
		PaymentMethodsApp:    dal.PartnerAppStripe,
		PaymentAppCustomerID: sql.NullString{Valid: true, String: sPaymentMethod.Customer.ID},
		PaymentAppMethodID:   sql.NullString{Valid: true, String: sPaymentMethod.ID},
	}
}
