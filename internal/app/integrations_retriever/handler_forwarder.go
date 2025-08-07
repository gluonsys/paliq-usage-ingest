package integrations_retriever

import (
	"context"
	"encoding/json"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
)

func (r *Retriever) forward(ctx context.Context, message entities.IntegrationScheduleSQSMessage) (int, error) {
	var mapping entities.FieldMapping
	if err := json.Unmarshal(message.Mapping.Bytes, &mapping); err != nil {
		log.Errorf(" couldn't read mapping json for companyID:%d, Integration:%v", message.CompanyID, message.PartnerApp)
		return 0, err
	}

	switch message.PartnerApp {
	case dal.PartnerAppStripe:
		switch message.SyncType {
		case utils.SyncTypeFrom:
			switch message.SyncEntity {
			case utils.SyncEntityAccountId:
				return r.downloadStripeCustomers(ctx, message, mapping.AccountId)
			case utils.SyncEntityAccount:
				return r.downloadStripeCustomers(ctx, message, mapping.Account)
			case utils.SyncEntityPayment:
				return r.downloadStripePayments(ctx, message)
			case utils.SyncEntityProduct:
				log.Infof("PartnerApp %v function %s not supported..", message.PartnerApp, message.SyncEntity)
			default:
				log.Errorf("PartnerApp %v not supported..", message.PartnerApp)
			}
		default:
			log.Errorf("The message was sent to the wrong queue.. %v", message)
		}
	default:
		log.Errorf("PartnerApp %v not supported..", message.PartnerApp)
	}
	return 0, nil
}
