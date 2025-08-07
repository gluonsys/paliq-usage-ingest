package billing_api

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgtype"
	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/client"
	"net/http"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
)

func (bh *BillingHandler) setupPaymentWebhook(writer http.ResponseWriter, request *http.Request) {
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" setupStripePaymentWebhook: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	company, err := bh.db.GetCompany(request.Context(), companyID)

	if err != nil {
		log.Errorf("setupPaymentWebhook:GetCompany: companyID :%d, %v", companyID, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	integrationID := request.URL.Query().Get(integration)
	log.Debugf("got integrationID param %s", integrationID)

	if integrationID == "stripe" {
		err = bh.setupStripePaymentWebhook(request.Context(), company)
		if err != nil {
			log.Errorf("setupStripePaymentWebhook: %d, %v", companyID, err)
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
	}

	log.Infof("created %s webhook companyID :%d", integrationID, companyID)
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = integrationID
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}

func (bh *BillingHandler) setupStripePaymentWebhook(ctx context.Context, company dal.Company) error {
	companyUID := company.Uid.UUID.String()
	log.Infof("getting stripe key ...")
	secretName := strings.Join([]string{bh.appEnv, "integrations", companyUID, "stripe"}, "/")
	secret, err := utils.GetSecret(secretName, bh.appRegion)
	if err != nil {
		log.Errorf("error getting secret =%v", err)
		return err
	}
	stripeCredentials := entities.StripeCredentials{}
	err = json.Unmarshal([]byte(secret), &stripeCredentials)
	if err != nil {
		log.Errorf("error reading from secret %v, %v", secret, err)
		return err
	}
	config := &stripe.BackendConfig{
		MaxNetworkRetries: stripe.Int64(2),
	}
	stripeClient := &client.API{}
	stripeClient.Init(stripeCredentials.AccessToken, &stripe.Backends{
		API:     stripe.GetBackendWithConfig(stripe.APIBackend, config),
		Uploads: stripe.GetBackendWithConfig(stripe.UploadsBackend, config),
	})

	stripeEndpoint := strings.Join([]string{bh.webhookEndpoint, "stripe", companyUID}, "/")
	params := &stripe.WebhookEndpointParams{
		EnabledEvents: []*string{
			stripe.String("charge.succeeded"),
		},
		URL:         stripe.String(stripeEndpoint),
		Description: stripe.String("Paliq webhook"),
	}
	params.AddMetadata("paliq_company_uid", companyUID)
	we, err := stripeClient.WebhookEndpoints.New(params)
	if err != nil {
		log.Errorf("error creating webhook for company %s, %v", companyUID, err)
		return err
	}

	setAppDataParams := dal.SetAppDataParams{
		CompanyID:   company.ID,
		AppName:     "stripe",
		Path:        "{webhook_secret}",
		Replacement: pgtype.JSONB{},
	}
	err = setAppDataParams.Replacement.Set(we.Secret)
	if err != nil {
		log.Errorf("SetAppDataParams Secret: %v, error %v", we.Secret, err)
		return err
	}
	err = bh.db.SetAppData(ctx, setAppDataParams)
	if err != nil {
		log.Errorf("SetAppData error %v", err)
		return err
	}

	return nil
}
