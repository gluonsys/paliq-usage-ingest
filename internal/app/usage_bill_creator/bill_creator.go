package usage_bill_creator

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/billing"
	"paliq-usage/internal/pkg/commands"
	"paliq-usage/internal/pkg/costs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/paliq_errors"
	"paliq-usage/internal/pkg/s3_lib"
	"paliq-usage/internal/pkg/sqs_lib"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"strings"
	"time"
)

type BillCreator struct {
	db                      *dal.Queries
	pgxConn                 *pgx.Conn
	jcClient                *job_control.JobControlClient
	externalCommunicatorSQS *sqs_lib.SqsClient
	S3Client                *s3_lib.S3Client
	commandExecutorSQS      *sqs_lib.SqsClient
	billsStoreBucket        string
	defaultBillTemplate     string
}

func NewBillCreator(ctx context.Context, cfg *configs.Config, opts ...func(s *BillCreator)) (*BillCreator, error) {
	bC := &BillCreator{}
	jcClient, err := job_control.NewJobControlClient(cfg.JobControlTable, cfg.Region)
	if err != nil {
		log.Error("Could not initialize the TypedJob Control client..", err)
		return nil, err
	}
	bC.jcClient = jcClient
	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	pgxConn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Error("Could not initialize BillCreator: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	pgxConn.Config().LogLevel = pgx.LogLevelDebug
	bC.pgxConn = pgxConn
	queries := dal.New(pgxConn)
	bC.db = queries
	externalCommunicatorSQS, err := sqs_lib.NewSqsClient(cfg.PostProcessingSQSName, cfg.Region)

	if err != nil {
		log.Error("Could not initialize externalCommunicatorSQS Creator..", err)
		return nil, err
	}
	commandExecutorSQS, err := sqs_lib.NewSqsClient(cfg.CommandExAsyncSQSName, cfg.Region)
	if err != nil {
		log.Error("Could not initialize commandExecutorSQS Creator..", err)
		return nil, err
	}

	if bC.S3Client == nil {
		s3Client, err := s3_lib.NewS3Client(cfg.Region)
		if err != nil {
			log.Error("Could not initialize the S3 client..", err)
			return nil, err
		}
		bC.S3Client = s3Client
	}
	bC.billsStoreBucket = cfg.BillsStoreBucket
	bC.externalCommunicatorSQS = externalCommunicatorSQS
	bC.commandExecutorSQS = commandExecutorSQS
	return bC, nil
}

func (bc *BillCreator) ConsumeSQSEvent(events *events.SQSEvent) error {
	ctx := context.Background()
	now := time.Now()
	log.Info("Event: ", events)
	totalBills := len(events.Records)
	if totalBills > 1 {
		log.Error(" mis-configured consumer. The batch size should be 1")
		return errors.New(paliq_errors.ErrMisConfiguredSQSBatchSize)
	}
	record := events.Records[0]
	billingScheduleMsg := &entities.BillingScheduleSQSMessage{}
	err := json.Unmarshal([]byte(record.Body), billingScheduleMsg)
	if err != nil {
		log.Errorf("invalid json in message: %v,  %v", record.Body, err)
		return nil
	}
	if (billingScheduleMsg.PlanType == billing.PlanTypePrePaidUsage ||
		billingScheduleMsg.PlanType == billing.PlanTypePrePaidCredit) &&
		billingScheduleMsg.BillingStartDate.After(now) {
		log.Error(errors.New(paliq_errors.ErrBillPrePaidStartDateInFuture))
		return nil
	} else if billingScheduleMsg.PlanType != billing.PlanTypePrePaidUsage &&
		billingScheduleMsg.PlanType != billing.PlanTypePrePaidCredit &&
		billingScheduleMsg.BillingEndDate.After(now) {
		log.Error(errors.New(paliq_errors.ErrBillEndDateInFuture))
		return nil
	}
	if billingScheduleMsg.BillingStartDate.After(billingScheduleMsg.BillingEndDate) {
		log.Error(errors.New(paliq_errors.ErrBillEndDateBeforeStartDate))
		return nil
	}
	var ownerID string
	if !bc.shouldCreateBill(*billingScheduleMsg, &ownerID) {
		log.Infof(" bill already created..%v", *billingScheduleMsg)
		return nil
	}
	defer bc.release(ownerID, *billingScheduleMsg)
	log.Infof("Creating bill now for .., %v", *billingScheduleMsg)
	billUuid, err := bc.createBill(ctx, *billingScheduleMsg)
	if err != nil {
		log.Errorf(" Error creating bill  %v,    %v", *billingScheduleMsg, err)
		if strings.HasPrefix(err.Error(), paliq_errors.BillingErrorType) {
			return nil
		}
		return err
	}
	bc.createBillPdf(ctx, *billingScheduleMsg.CompanyID, billingScheduleMsg.CustomerPlanID, billUuid, *billingScheduleMsg.BillingScheduleUID)
	if billingScheduleMsg.PaymentTransactionInfo.Valid {
		bc.triggerPrePaymentDownload(billUuid, billingScheduleMsg)
	}

	log.Info("Done with one sqs record for creating bill..")
	return nil
}

func (bc *BillCreator) triggerPrePaymentDownload(billUuid uuid.NullUUID, message *entities.BillingScheduleSQSMessage) {
	if message.PaymentTransactionInfo.Valid {
		command := entities.Command{Target: commands.TargetStripe, CommandName: commands.DownloadPaymentByPaymentID}
		args := make(map[string]string)
		companyID := strconv.FormatInt(*message.CompanyID, 10)
		args[commands.ArgCompanyID] = companyID
		args[commands.ArgCustomerUUID] = message.CustomerID.String()
		args[commands.ArgInvoiceUID] = billUuid.UUID.String()
		args[commands.ArgPaymentID] = strings.Split(message.PaymentTransactionInfo.String, "|")[1]
		command.CommandArgs = args
		cmdBody, _ := json.Marshal(command)
		if err := bc.commandExecutorSQS.SendMessage(string(cmdBody)); err != nil {
			log.Errorf("faild to send the command to the executor for invoiceUUID:%s message:%v %v", billUuid, message, err)
		}
	}
}

func (bc *BillCreator) createBill(ctx context.Context, message entities.BillingScheduleSQSMessage) (uuid.NullUUID, error) {
	companyID := message.CompanyID
	externalCustomerID := message.ExternalCustomerID
	customerID := message.CustomerID
	billingStartDate := message.BillingStartDate
	billingEndDate := message.BillingEndDate
	planID := message.CustomerPlanID
	var saveBill dal.SaveCustomerBillParams
	var updateCustomerCreditsParamsArray []dal.UpdateCustomerCreditsParams
	txCtx, _ := context.WithCancel(ctx)
	dbCtx, _ := context.WithCancel(ctx)
	tx, err := bc.pgxConn.BeginTx(txCtx, pgx.TxOptions{IsoLevel: pgx.Serializable, AccessMode: pgx.ReadWrite})
	log.Infof("save: Got transaction")
	if err != nil {
		log.Errorf(" couldn't create transaction: %v", err)
		return uuid.NullUUID{}, err
	}
	defer tx.Rollback(txCtx)
	if message.PlanType == billing.PlanTypePrePaidUsage ||
		message.PlanType == billing.PlanTypePrePaidCredit {
		saveBill, updateCustomerCreditsParamsArray, err = costs.CreatePrepaidBill(dbCtx, bc.db, companyID, planID,
			customerID, externalCustomerID, billingStartDate, billingEndDate)
		saveBill.Status = billing.BillStatusPrepaid
	} else {
		saveBill, updateCustomerCreditsParamsArray, err = costs.CreateBill(txCtx, dbCtx, tx, bc.pgxConn, bc.db, companyID, planID,
			customerID, externalCustomerID, billingStartDate, billingEndDate, *message.BillingScheduleUID, message.ScheduleProcessed)
		if err != nil { // We have already logged in the CreateBill, but we log here as well to trigger
			// alerts.
			log.Errorf(" CreateBillError companyID:%d,planID:%s", *companyID, planID.String())
			return uuid.NullUUID{
				Valid: false,
			}, fmt.Errorf(paliq_errors.BillingErrorType)
		}
		saveBill.Status = billing.BillStatusNew
	}
	saveBill.PricingPlanType = sql.NullString{Valid: true, String: message.PlanType}
	saveBill.BillNumber = fmt.Sprintf("%d", *message.BillingSequence)
	saveBill.BillingScheduleID = sql.NullString{String: *message.BillingScheduleUID, Valid: true}
	return bc.save(txCtx, dbCtx, tx, *message.BillingScheduleUID, saveBill, updateCustomerCreditsParamsArray)
}

func (bc *BillCreator) updateCustomerPlan(ctx context.Context, message entities.BillingScheduleSQSMessage) {
	plan, err := bc.db.GetAccountPlan(ctx, dal.GetAccountPlanParams{
		CompanyID: *message.CompanyID,
		Uid:       uuid.NullUUID{Valid: true, UUID: message.CustomerPlanID},
	})

	if err != nil {
		log.Errorf(" error while updateCustomerPlan: GetAccountPlan %v", err)
		return
	}
	if plan.EndDate.Before(message.ScheduleProcessed) {
		log.Infof(" attempting to end plan..")
		err = bc.db.UpdateAccountPlanStatus(ctx, dal.UpdateAccountPlanStatusParams{
			CompanyID:   *message.CompanyID,
			Uid:         uuid.NullUUID{Valid: true, UUID: message.CustomerPlanID},
			Status:      billing.PlanStatusEnded,
			DateUpdated: message.ScheduleProcessed,
		})
		if err != nil {
			log.Errorf(" error while updateCustomerPlan: UpdateAccountPlanStatus %v", err)
			return
		}
	}
}

func (bc *BillCreator) ShutDown(ctx context.Context) {
	bc.pgxConn.Close(ctx)
}
