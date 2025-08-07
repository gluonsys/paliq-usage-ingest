package stripe

import (
	"context"
	"database/sql"
	"github.com/jackc/pgx/v4"
	"paliq-usage/internal/pkg/commands"
	"paliq-usage/internal/pkg/dal"
	"strconv"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
)

// Downloads all payments for a customer.
func (ch *CommandsHandler) downloadStripePayments(ctx context.Context, args map[string]string) error {
	account := ctx.Value(commands.CustomerAccountCtxKey).(*dal.Account)
	params := &stripe.ChargeListParams{}
	params.Filters.AddFilter("limit", "", strconv.Itoa(pageSize))

	cIter := ch.stripeClient.Charges.List(params)
	if err := cIter.Err(); err != nil {
		log.Errorf("Error downloading payment data from stripe for companyID :%d account:%s", account.CompanyID, account.Uid.UUID.String())
		return err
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
				CompanyID:       account.CompanyID,
				TransactionID:   sC.ID,
				TransactionDate: time.Unix(sC.Created, 0),
				Amount:          sC.Amount,
				AmountCaptured:  sC.AmountCaptured,
				AmountRefunded:  sC.AmountRefunded,
				Currency:        string(sC.Currency),
				InvoiceID:       invoiceID,
				CustomerID:      sC.Customer.ID,
			}
			stripeStagingCharges = append(stripeStagingCharges, pC)
			totalChargesTried++
			pageEndAt = sC
		}
		err := ch.saveToChargesStaging(ctx, account.CompanyID, stripeStagingCharges)
		if err != nil {
			log.Errorf("Total charges imported: %d, import abandoned midway.", totalChargesImported)
			return err
		}
		totalChargesImported += totalChargesTried
		totalChargesTried = 0
		params.Filters.AddFilter("starting_after", "", pageEndAt.ID)
		chargesAvailable = cIter.ChargeList().HasMore
		cIter = ch.stripeClient.Charges.List(params)
	}
	log.Infof("Total charges imported without any errors: %d", totalChargesImported)
	return nil
}

func (ch *CommandsHandler) saveToChargesStaging(ctx context.Context, companyId int64, stagingCharges []dal.UpsertIntegrationStagingChargesParams) error {
	batch := &pgx.Batch{}
	rowsAffected := int64(0)

	log.Infof("saveToChargesStaging: Began batch creation..")
	for _, row := range stagingCharges {
		batch.Queue(dal.UpsertIntegrationStagingCharges, row.AppName, companyId,
			row.TransactionID, row.TransactionDate,
			row.Amount, row.AmountCaptured, row.AmountRefunded, row.Currency,
			row.InvoiceID, row.CustomerID, row.DateCreated,
		)
	}
	br := ch.pgxConn.SendBatch(ctx, batch)
	defer br.Close()
	cTag, err := br.Exec()
	rowsAffected += cTag.RowsAffected()
	if err != nil {
		log.Errorf("Unable to execute statements in batch queue %v\n", err)
		return err
	}

	log.Infof("updateCharges: Committing the insert charges usage transaction now.. saved %d charges", rowsAffected)
	return nil
}
