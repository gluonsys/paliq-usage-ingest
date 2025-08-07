package invoice_workflow_scheduler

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

type InvoiceWorkflowScheduler struct {
	db      *dal.Queries
	sqs     *sqs_lib.SqsClient
	pgxConn *pgx.Conn
}

func NewInvoiceWorkflowScheduler(ctx context.Context, cfg *configs.Config) (*InvoiceWorkflowScheduler, error) {
	log.Info("Starting NewInvoiceWorkflowScheduler constructor..")
	b := &InvoiceWorkflowScheduler{}
	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	pgxConn, err := pgx.Connect(ctx, connStr)

	if err != nil {
		log.Error("Could not initialize InvoiceWorkflowScheduler: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	queries := dal.New(pgxConn)
	b.db = queries
	sqs, err := sqs_lib.NewSqsClient(cfg.InvoiceSchedulerOutSQSName, cfg.Region)
	if err != nil {
		log.Error("Could not initialize InvoiceWorkflowScheduler: : Failed to setup SQS Client", err)
		return nil, err
	}
	b.sqs = sqs
	b.pgxConn = pgxConn
	return b, nil
}

func (s *InvoiceWorkflowScheduler) Handle(ctx context.Context) {
	companies, err := s.db.GetCompaniesWithInvoices(ctx)
	if err != nil {
		log.Error("Error with GetInvoicesInInitialState ....", err)
	}
	totalCount := 0
	errorCount := 0
	successCount := 0
	for _, company := range companies {
		totalCount++
		err = s.sendToInvoiceWorkflow(toScheduleSQSMessage(company))
		if err != nil {
			log.Errorf("Couldn't send invoice workflow schedule.. %v,  %v", company, err)
			errorCount++
		} else {
			successCount++
		}
	}
	log.Infof("Done sending %d eligible unprocessed bills to the queue.. successCount:%d, errorCount:%d", totalCount, successCount, errorCount)
}

func toScheduleSQSMessage(company dal.GetCompaniesWithInvoicesRow) entities.InvoiceWorkflowScheduleSQSMessage {
	return entities.InvoiceWorkflowScheduleSQSMessage{
		CompanyID:                   company.ID,
		CompanyUID:                  company.Uid.UUID,
		InvoiceEmailAddress:         company.PrimaryBillingUserEmail.String,
		InvoiceEmailName:            company.PrimaryBillingUserName.String,
		InvoiceSendDueEmail:         company.InvoiceSendDueEmail,
		InvoiceAutoApproveDays:      company.InvoiceAutoApproveDays,
		InvoiceSendDueEmailDays:     company.InvoiceSendDueEmailDays,
		InvoiceSendOverdueEmailDays: company.InvoiceSendOverdueEmailDays,
	}
}

func (s *InvoiceWorkflowScheduler) sendToInvoiceWorkflow(message entities.InvoiceWorkflowScheduleSQSMessage) error {
	msgBytes, err := json.Marshal(message)
	if err != nil {
		return err
	}
	return s.sqs.SendMessage(string(msgBytes))
}

func (s *InvoiceWorkflowScheduler) ShutDown(ctx context.Context) {
	_ = s.pgxConn.Close(ctx)
}
