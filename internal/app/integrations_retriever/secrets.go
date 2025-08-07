package integrations_retriever

import (
	"encoding/json"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
)

func (r *Retriever) getIntegrationCreds(message *entities.IntegrationScheduleSQSMessage) (interface{}, error) {
	secretName := strings.Join([]string{r.appEnv, integrations, message.CompanyUID.String(), string(message.PartnerApp)}, "/")
	secret, err := utils.GetSecret(secretName, r.appRegion)
	if err != nil {
		return "", err
	}
	switch message.PartnerApp {
	case dal.PartnerAppStripe:
		stripeCredentials := entities.StripeCredentials{}
		err := json.Unmarshal([]byte(secret), &stripeCredentials)
		if err != nil {
			return "", err
		}
		return stripeCredentials, nil
	default:
		log.Errorf("PartnerApp %v not supported..", message.PartnerApp)
	}
	return "", nil
}
