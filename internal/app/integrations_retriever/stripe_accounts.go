package integrations_retriever

import (
	"context"
	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/client"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"strconv"
)

const (
	invalidValue     = "invalid Value"
	maxStripeRetries = 4
	pageSize         = 500
)

func (r *Retriever) downloadStripeCustomers(ctx context.Context, message entities.IntegrationScheduleSQSMessage, mapping map[string]string) (int, error) {
	log.Infof("Downloading stripe customers for the integration... %v", message)
	mFunc, err := r.integrationAccountMappingFunc(message.PartnerApp, mapping)
	if err != nil {
		return 0, err
	}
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
	params := &stripe.CustomerListParams{}
	params.Filters.AddFilter("limit", "", strconv.Itoa(pageSize))

	cIter := stripeClient.Customers.List(params)
	if err := cIter.Err(); err != nil {
		log.Errorf("Error downloading data from stripe for %v", message)
		return 0, err
	}
	totalCustomersImported := 0
	customersAvailable := true
	for customersAvailable {
		var stripeStagingAccounts []dal.UpsertIntegrationPartnerStagingCustomersParams
		totalCustomersTried := 0
		var pageEndAt *stripe.Customer
		for cIter.Next() {
			sC := cIter.Customer()
			pA, err := mFunc(*sC)
			if err != nil {
				return totalCustomersImported, err
			}
			pA.PartnerCustomerID = sC.ID
			stripeStagingAccounts = append(stripeStagingAccounts, pA)
			totalCustomersTried++
			pageEndAt = sC
		}
		err = r.saveToIntegrationAccountsStaging(ctx, message.SyncEntity, message.CompanyID, stripeStagingAccounts, message.RequestedAt)
		if err != nil {
			log.Errorf("Total accounts imported: %d, import abandoned midway.", totalCustomersImported)
			return totalCustomersImported, err
		}
		totalCustomersImported += totalCustomersTried
		totalCustomersTried = 0
		params.Filters.AddFilter("starting_after", "", pageEndAt.ID)
		customersAvailable = cIter.CustomerList().HasMore
		cIter = stripeClient.Customers.List(params)
	}
	log.Infof("Total customers imported without any errors: %d", totalCustomersImported)
	return totalCustomersImported, nil
}
