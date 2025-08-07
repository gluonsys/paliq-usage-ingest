package usage_billing_scheduler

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
)

type BillingScheduler struct {
	db             *dal.Queries
	billCreatorSQS *sqs_lib.SqsClient
	pgxConn        *pgx.Conn
}

func NewBillingScheduler(ctx context.Context, cfg *configs.Config, opts ...func(s *BillingScheduler)) (*BillingScheduler, error) {
	log.Info("Starting NewBillingScheduler constructor..")
	b := &BillingScheduler{}
	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	pgxConn, err := pgx.Connect(ctx, connStr)

	if err != nil {
		log.Error("Could not initialize BillingScheduler: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	queries := dal.New(pgxConn)
	b.db = queries
	aggregatorSQS, err := sqs_lib.NewSqsClient(cfg.BillingSchedulerOutSQSName, cfg.Region)
	if err != nil {
		log.Error("Could not initialize BillingScheduler: : Failed to setup SQS Client", err)
		return nil, err
	}
	b.billCreatorSQS = aggregatorSQS
	b.pgxConn = pgxConn
	return b, nil
}

func (b *BillingScheduler) Handle(ctx context.Context) {
	tx, err := b.pgxConn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadOnly})
	if err != nil {
		return
	}
	defer tx.Rollback(ctx)
	qtx := b.db.WithTx(tx)
	log.Infof("Handle: Began transaction")

	companies, err := qtx.ListCompanies(ctx)
	totalBillable := 0
	errorCount := 0
	successCount := 0
	if err != nil {
		log.Error("Error with ListCompanies ....", err)
	}
	for i, company := range companies {
		log.Infof("company: %d  %v", i, company)
		billingSchedules, err := qtx.GetDueCustomerBillingScheduleByCompany(ctx, company.ID)
		if err != nil {
			log.Error("Error with GetCustomerBillingSchedulesByCompany ....", err)
		}
		for _, billingSchedule := range billingSchedules {
			totalBillable++
			err = b.sendToBillCreator(toBillingScheduleSQSMessage(billingSchedule))
			if err != nil {
				log.Errorf("Couldn't send billing schedule.. %v,  %v", billingSchedule, err)
				errorCount++
			} else {
				successCount++
			}
		}
	}
	tx.Commit(ctx)
	log.Infof("Done sending %d eligible billing schedules to the aggregator queue.. successCount:%d, errorCount:%d", totalBillable, successCount, errorCount)
}

func toBillingScheduleSQSMessage(billingSchedule dal.GetDueCustomerBillingScheduleByCompanyRow) entities.BillingScheduleSQSMessage {
	billingScheduleID := billingSchedule.Uid.UUID.String()
	return entities.BillingScheduleSQSMessage{
		CompanyID:              &billingSchedule.CompanyID,
		BillingSequence:        &billingSchedule.BillingSequence,
		BillingEndDate:         billingSchedule.BillingEndDate,
		CustomerPlanID:         billingSchedule.CustomerPlanID,
		BillingStartDate:       billingSchedule.BillingStartDate,
		CustomerID:             billingSchedule.CustomerID,
		BillingScheduleUID:     &billingScheduleID,
		ScheduleType:           utils.BillingScheduleWithCustomerPlan,
		ExternalCustomerID:     billingSchedule.ExternalGuid.String,
		PlanType:               billingSchedule.PlanType,
		PaymentTransactionInfo: billingSchedule.PaymentTransactionInfo,
	}
}

func (b *BillingScheduler) sendToBillCreator(message entities.BillingScheduleSQSMessage) error {
	log.Infof("Billing Schedule... %v", message)
	msgBytes, err := json.Marshal(message)
	if err != nil {
		return err
	}
	return b.billCreatorSQS.SendMessage(string(msgBytes))
}

func (b *BillingScheduler) ShutDown(ctx context.Context) {
	b.pgxConn.Close(ctx)
}
