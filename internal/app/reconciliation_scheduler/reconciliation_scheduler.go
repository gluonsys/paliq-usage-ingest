package reconciliation_scheduler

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
	"strconv"
	"strings"
	"time"
)

type ReconciliationScheduler struct {
	db                *dal.Queries
	reconciliationSQS *sqs_lib.SqsClient
	pgxConn           *pgx.Conn
}
type CompanyEvent struct {
	CompanyID *string `json:"company_id"`
}

func NewReconciliationScheduler(ctx context.Context, cfg *configs.Config, opts ...func(s *ReconciliationScheduler)) (*ReconciliationScheduler, error) {
	log.Info("Starting NewReconciliationScheduler constructor..")
	r := &ReconciliationScheduler{}
	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	pgxConn, err := pgx.Connect(ctx, connStr)

	if err != nil {
		log.Error("Could not initialize ReconciliationScheduler: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	queries := dal.New(pgxConn)
	r.db = queries
	reconciliationSQS, err := sqs_lib.NewSqsClient(cfg.ReconciliationSchedulerOutSQSName, cfg.Region)
	if err != nil {
		log.Error("Could not initialize ReconciliationScheduler: : Failed to setup SQS Client", err)
		return nil, err
	}
	r.reconciliationSQS = reconciliationSQS
	r.pgxConn = pgxConn
	return r, nil
}

func (r *ReconciliationScheduler) Handle(ctx context.Context, companyEvent *CompanyEvent) {
	var companies []dal.Company
	if companyEvent != nil && companyEvent.CompanyID != nil {
		companyID, err := strconv.ParseInt(*companyEvent.CompanyID, 10, 64)
		if err != nil {
			log.Errorf("Error with companyID Parsing.. ... %v,  %v", *companyEvent, err)
			return
		}
		company, err := r.db.GetCompany(ctx, companyID)
		if err != nil {
			log.Error("Error with GetCompany ....%d", *companyEvent.CompanyID, err)
			return
		}
		companies = append(companies, company)
	} else {
		companiesList, err := r.db.ListCompanies(ctx)
		if err != nil {
			log.Error("Error with ListCompanies ....", err)
			return
		}
		for _, company := range companiesList {
			companies = append(companies, company)
		}
	}

	totalReconcilable := 0
	errorCount := 0
	successCount := 0

	now := time.Now()
	for i, company := range companies {
		log.Infof("company: %d  %v", i, company)
		billingSchedules, err := r.db.GetUnreconciledPrepaidCustomerBillingScheduleByCompany(ctx,
			dal.GetUnreconciledPrepaidCustomerBillingScheduleByCompanyParams{
				CompanyID:      company.ID,
				LastReconciled: now,
			})
		if err != nil {
			log.Error("Error with GetUnreconciledPrepaidCustomerBillingScheduleByCompany ....", err)
		}
		for _, billingSchedule := range billingSchedules {
			totalReconcilable++
			err = r.sendToBillReconciliator(toBillingScheduleSQSMessage(now, billingSchedule))
			if err != nil {
				log.Errorf("Couldn't send billing schedule.. %v,  %v", billingSchedule, err)
				errorCount++
			} else {
				successCount++
			}
		}
	}
	log.Infof("Done sending %d eligible billing schedules to the aggregator queue.. successCount:%d, errorCount:%d", totalReconcilable, successCount, errorCount)
}

func toBillingScheduleSQSMessage(processTime time.Time, billingSchedule dal.GetUnreconciledPrepaidCustomerBillingScheduleByCompanyRow) entities.BillingScheduleSQSMessage {
	billingScheduleID := billingSchedule.Uid.UUID.String()
	isFinalReconciliation := false
	if processTime.After(billingSchedule.BillingEndDate) {
		isFinalReconciliation = true
	}
	return entities.BillingScheduleSQSMessage{
		CompanyID:             &billingSchedule.CompanyID,
		BillingSequence:       &billingSchedule.BillingSequence,
		BillingEndDate:        billingSchedule.BillingEndDate,
		CustomerPlanID:        billingSchedule.CustomerPlanID,
		PricingPlanID:         billingSchedule.PricingPlanID,
		BillingStartDate:      billingSchedule.BillingStartDate,
		CustomerID:            billingSchedule.CustomerID,
		BillingScheduleUID:    &billingScheduleID,
		ScheduleType:          utils.BillingScheduleWithCustomerPlan,
		ExternalCustomerID:    billingSchedule.ExternalGuid.String,
		PlanType:              billingSchedule.PlanType,
		ScheduleProcessed:     processTime,
		LastReconciled:        billingSchedule.LastReconciled,
		IsFinalReconciliation: isFinalReconciliation,
	}

}

func (r *ReconciliationScheduler) sendToBillReconciliator(message entities.BillingScheduleSQSMessage) error {
	log.Infof("Billing Schedule... %v", message)
	msgBytes, err := json.Marshal(message)
	if err != nil {
		return err
	}
	return r.reconciliationSQS.SendMessage(string(msgBytes))
}

func (r *ReconciliationScheduler) ShutDown(ctx context.Context) {
	r.pgxConn.Close(ctx)
}
