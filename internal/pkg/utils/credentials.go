package utils

import (
	"encoding/json"
	log "github.com/sirupsen/logrus"
	"strings"
)

const (
	secretType = "integrations"
)
const (
	PartnerAppStripe         = "stripe"
	PartnerAppSalesforce     = "salesforce"
	PartnerAppNetsuite       = "netsuite"
	PartnerAppAwsMarketplace = "aws_marketplace"
)

type PaliqStripeCredentials struct {
	LiveKey    string `json:"live_key,omitempty"`
	LiveSecret string `json:"live_secret,omitempty"`
}

func GetPaliqIntegrationCreds(appEnv, appRegion string, partnerApp string) (interface{}, error) {
	secretName := strings.Join([]string{appEnv, "paliq", partnerApp + "_creds"}, "/")
	secret, err := GetSecret(secretName, appRegion)
	if err != nil {
		return "", err
	}
	switch partnerApp {
	case PartnerAppStripe:
		stripeCredentials := PaliqStripeCredentials{}
		err := json.Unmarshal([]byte(secret), &stripeCredentials)
		if err != nil {
			return "", err
		}
		return stripeCredentials, nil
	default:
		log.Errorf("PartnerApp %v not supported..", partnerApp)
	}
	return "", nil
}
