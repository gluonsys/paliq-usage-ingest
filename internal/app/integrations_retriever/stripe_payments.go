package integrations_retriever

import (
	"context"
	"database/sql"
	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/client"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"strconv"
	"time"
)

func (r *Retriever) downloadStripePayments(ctx context.Context, message entities.IntegrationScheduleSQSMessage) (int, error) {
	log.Infof("Downloading stripe payments for the integration... %v", message)
	creds, err := r.getIntegrationCreds(&message)
	if err != nil {
		return 0, err
	}
	stripeCreds := creds.(entities.StripeCredentials)
	config := &stripe.BackendConfig{
		MaxNetworkRetries: stripe.Int64(maxStripeRetries), // Zero retries
	}
	stripeClient := &client.API{}
	stripeClient.Init(stripeCreds.AccessToken, &stripe.Backends{
		API:     stripe.GetBackendWithConfig(stripe.APIBackend, config),
		Uploads: stripe.GetBackendWithConfig(stripe.UploadsBackend, config),
	})
	params := &stripe.ChargeListParams{}
	params.Filters.AddFilter("limit", "", strconv.Itoa(pageSize))
	if message.LastSyncAt.Valid {
		params.Filters.AddFilter("created", "gte", strconv.FormatInt(message.LastSyncAt.Time.Unix(), 10))
	}

	cIter := stripeClient.Charges.List(params)
	if err := cIter.Err(); err != nil {
		log.Errorf("Error downloading payment data from stripe for %v", message)
		return 0, err
	}
	totalChargesImported := 0
	chargesAvailable := true
	for chargesAvailable {
		var stripeStagingCharges []dal.UpsertIntegrationStagingChargesParams
		totalChargesTried := 0
		var pageEndAt *stripe.Charge
		for cIter.Next() {
			sC := cIter.Charge()
			if sC.Customer == nil {
				continue
			}
			invoiceID := sql.NullString{
				String: "",
				Valid:  false,
			}
			if sC.Invoice != nil {
				invoiceID = sql.NullString{
					String: sC.Invoice.ID,
					Valid:  true,
				}
			}
			pC := dal.UpsertIntegrationStagingChargesParams{
				AppName:         dal.PartnerAppStripe,
				CompanyID:       message.CompanyID,
				TransactionID:   sC.ID,
				TransactionDate: time.Unix(sC.Created, 0),
				Amount:          sC.Amount,
				AmountCaptured:  sC.AmountCaptured,
				AmountRefunded:  sC.AmountRefunded,
				Currency:        string(sC.Currency),
				InvoiceID:       invoiceID,
				CustomerID:      sC.Customer.ID,
				DateCreated:     message.RequestedAt,
			}
			stripeStagingCharges = append(stripeStagingCharges, pC)
			totalChargesTried++
			pageEndAt = sC
		}
		err = r.saveToIntegrationChargesStaging(ctx, message.CompanyID, stripeStagingCharges)
		if err != nil {
			log.Errorf("Total charges imported: %d, import abandoned midway.", totalChargesImported)
			return totalChargesImported, err
		}
		totalChargesImported += totalChargesTried
		totalChargesTried = 0
		params.Filters.AddFilter("starting_after", "", pageEndAt.ID)
		chargesAvailable = cIter.ChargeList().HasMore
		cIter = stripeClient.Charges.List(params)
	}
	log.Infof("Total charges imported without any errors: %d", totalChargesImported)
	return totalChargesImported, nil
}
