package integrations_scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/sqs_lib"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

type IntegrationScheduler struct {
	db                      *dal.Queries
	integrationRetrieverSQS *sqs_lib.SqsClient
	pgxConn                 *pgx.Conn
}

func NewIntegrationScheduler(ctx context.Context, cfg *configs.Config, opts ...func(s *IntegrationScheduler)) (*IntegrationScheduler, error) {
	log.Info("Starting NewIntegrationScheduler constructor..")
	b := &IntegrationScheduler{}
	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	pgxConn, err := pgx.Connect(ctx, connStr)

	if err != nil {
		log.Error("Could not initialize IntegrationScheduler: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	queries := dal.New(pgxConn)
	b.db = queries
	retrieverSQS, err := sqs_lib.NewSqsClient(cfg.IntegrationsSchedulerOutSQSName, cfg.Region)
	if err != nil {
		log.Error("Could not initialize IntegrationScheduler: : Failed to setup SQS Client", err)
		return nil, err
	}
	b.integrationRetrieverSQS = retrieverSQS
	b.pgxConn = pgxConn
	return b, nil
}

func (b *IntegrationScheduler) Handle(ctx context.Context) {
	log.Infof(" Cloudwatch trigger received..")
	integrations, err := b.db.GetActiveIntegrations(ctx)
	errorCount := 0
	successCount := 0
	totalScanned := 0
	notReadyToSyncCountData := 0
	notReadyToSyncCharges := 0
	if err != nil {
		log.Error("Error with GetActiveIntegrations ....", err)
	}
	for _, integration := range integrations {
		log.Infof("Integration Attempting Sync check.. %v", integration)
		totalScanned++
		if b.isReadyToSyncData(integration) {
			messages := toIntegrationScheduleSQSMessagesOther(integration)
			for _, message := range messages {
				err = b.sendToIntegrationRetriever(message)
				if err != nil {
					log.Errorf("Couldn't send oher integration schedule.. %v,  %v", message, err)
					errorCount++
				} else {
					successCount++
				}
			}
		} else {
			notReadyToSyncCountData++
		}
		if b.isReadyToSendCharges(integration) {
			message := toIntegrationMessageSendCharges(integration)
			err = b.sendToIntegrationRetriever(message)
			if err != nil {
				log.Errorf("Couldn't send send charges integration schedule.. %v,  %v", message, err)
				errorCount++
			} else {
				successCount++
			}
		} else {
			notReadyToSyncCharges++
		}
	}
	log.Infof("Done sending eligible integration schedules to the integration retriever queue.. totalRecords Scanned:%d, notReadyToSyncData:%d,  notReadyToSyncCharges:%d successCount (product+customer):%d, errorCount (product+customer):%d", totalScanned, notReadyToSyncCountData, notReadyToSyncCharges, successCount, errorCount)
}

func toIntegrationScheduleSQSMessagesOther(integrationSchedule dal.GetActiveIntegrationsRow) []entities.IntegrationScheduleSQSMessage {
	now := time.Now()
	var messages []entities.IntegrationScheduleSQSMessage

	if integrationSchedule.ProductSync {
		msg := entities.IntegrationScheduleSQSMessage{
			CompanyID:     integrationSchedule.CompanyID,
			PartnerApp:    integrationSchedule.AppName,
			IntegrationID: integrationSchedule.ConnectedAppUid.UUID,
			CompanyUID:    integrationSchedule.CompanyUid.UUID,
			RequestedAt:   now,
			Attempt:       1,
			SyncType:      utils.SyncTypeFrom,
			SyncEntity:    utils.SyncEntityProduct,
			AppAccountID:  integrationSchedule.AppAccountID,
			Mapping:       integrationSchedule.Mapping,
		}
		messages = append(messages, msg)
	}
	if integrationSchedule.AccountSync {
		msg := entities.IntegrationScheduleSQSMessage{
			CompanyID:     integrationSchedule.CompanyID,
			PartnerApp:    integrationSchedule.AppName,
			IntegrationID: integrationSchedule.ConnectedAppUid.UUID,
			CompanyUID:    integrationSchedule.CompanyUid.UUID,
			RequestedAt:   now,
			Attempt:       1,
			SyncType:      utils.SyncTypeFrom,
			SyncEntity:    utils.SyncEntityAccount,
			AppAccountID:  integrationSchedule.AppAccountID,
			Mapping:       integrationSchedule.Mapping,
		}
		messages = append(messages, msg)
	} else if integrationSchedule.SendInvoice || integrationSchedule.ProductSync {
		msg := entities.IntegrationScheduleSQSMessage{
			CompanyID:     integrationSchedule.CompanyID,
			PartnerApp:    integrationSchedule.AppName,
			IntegrationID: integrationSchedule.ConnectedAppUid.UUID,
			CompanyUID:    integrationSchedule.CompanyUid.UUID,
			RequestedAt:   now,
			Attempt:       1,
			SyncType:      utils.SyncTypeFrom,
			SyncEntity:    utils.SyncEntityAccountId,
			AppAccountID:  integrationSchedule.AppAccountID,
			Mapping:       integrationSchedule.Mapping,
		}
		messages = append(messages, msg)
	}
	if integrationSchedule.PaymentSync {
		msg := entities.IntegrationScheduleSQSMessage{
			CompanyID:     integrationSchedule.CompanyID,
			PartnerApp:    integrationSchedule.AppName,
			IntegrationID: integrationSchedule.ConnectedAppUid.UUID,
			CompanyUID:    integrationSchedule.CompanyUid.UUID,
			RequestedAt:   now,
			Attempt:       1,
			SyncType:      utils.SyncTypeFrom,
			SyncEntity:    utils.SyncEntityPayment,
			AppAccountID:  integrationSchedule.AppAccountID,
			Mapping:       integrationSchedule.Mapping,
		}
		messages = append(messages, msg)
	}
	return messages
}

func toIntegrationMessageSendCharges(integrationSchedule dal.GetActiveIntegrationsRow) entities.IntegrationScheduleSQSMessage {
	return entities.IntegrationScheduleSQSMessage{
		CompanyID:     integrationSchedule.CompanyID,
		PartnerApp:    integrationSchedule.AppName,
		IntegrationID: integrationSchedule.ConnectedAppUid.UUID,
		CompanyUID:    integrationSchedule.CompanyUid.UUID,
		RequestedAt:   time.Now(),
		LastSyncAt:    integrationSchedule.LastDataSynced,
		Attempt:       1,
		SyncType:      utils.SyncTypeTo,
		SyncEntity:    utils.SyncEntityCharges,
		AppAccountID:  integrationSchedule.AppAccountID,
		Mapping:       integrationSchedule.Mapping,
	}
}

func (b *IntegrationScheduler) sendToIntegrationRetriever(message entities.IntegrationScheduleSQSMessage) error {
	log.Infof("Integration Schedule... %v", message)
	msgBytes, err := json.Marshal(message)
	if err != nil {
		return err
	}
	return b.integrationRetrieverSQS.SendMessage(string(msgBytes))
}

func (b *IntegrationScheduler) isReadyToSyncData(integration dal.GetActiveIntegrationsRow) bool {
	if !integration.ProductSync && !integration.AccountSync && !integration.SendInvoice && !integration.PaymentSync {
		return false
	}
	lastSyncTime := time.Unix(0, 0)
	now := time.Now()
	maxHrsPastLastSync := 4
	if integration.LastDataSynced.Valid {
		lastSyncTime = integration.LastDataSynced.Time
	}
	importFreq := integration.ImportDataFreq
	if importFreq == dal.ImportOtherFromAppFour {
		maxHrsPastLastSync = 4
	} else if importFreq == dal.ImportOtherFromAppEveryday {
		maxHrsPastLastSync = 24
	}
	log.Infof("isReadyToSyncData: companyID: %d, IntegrationID: %v, importFreq:%s, lastSyncTime:%v", integration.CompanyID, integration.ConnectedAppUid.UUID, importFreq, lastSyncTime)
	if lastSyncTime.Add(time.Duration(maxHrsPastLastSync) * time.Hour).After(now) {
		return false
	}
	return true
}

func (b *IntegrationScheduler) isReadyToSendCharges(integration dal.GetActiveIntegrationsRow) bool {
	return false
}

func (b *IntegrationScheduler) ShutDown(ctx context.Context) {
	b.pgxConn.Close(ctx)
}
