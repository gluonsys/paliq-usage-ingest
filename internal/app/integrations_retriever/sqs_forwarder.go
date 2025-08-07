package integrations_retriever

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
	"time"
)

func (r *Retriever) sqsForward(ctx context.Context, companyID int64, syncEntity string, integrationID uuid.UUID, requestedAt time.Time) {
	log.Infof("Forwarding data to sqs for auto merge of customer accounts... company: %d, requestedAt:%v", companyID, requestedAt)
	msg := entities.IntegrationsAutoMergeAccountsSQSMessage{
		CompanyID:   companyID,
		SyncEntity:  syncEntity,
		RequestedAt: requestedAt,
	}
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		log.Errorf(" Could not marhsal IntegrationsAutoMergeAccountsSQSMessage %v ", msg)
	}
	err = r.integrationsAutoMergeAccountsSqsClient.SendMessage(string(msgBytes))
	if err != nil {
		log.Errorf(" Could not send IntegrationsAutoMergeAccountsSQSMessage %v ", msg)
	} else {
		log.Infof(" Sent IntegrationsAutoMergeAccountsSQSMessage %v ", msg)
	}
}
