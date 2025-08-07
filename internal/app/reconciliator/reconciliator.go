package reconciliator

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Rhymond/go-money"
	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"math/big"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/billing"
	"paliq-usage/internal/pkg/costs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/paliq_errors"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

type Reconciliator struct {
	db       *dal.Queries
	pgxConn  *pgx.Conn
	jcClient *job_control.JobControlClient
}

func NewReconciliator(ctx context.Context, cfg *configs.Config, opts ...func(s *Reconciliator)) (*Reconciliator, error) {
	r := &Reconciliator{}
	jcClient, err := job_control.NewJobControlClient(cfg.JobControlTable, cfg.Region)
	if err != nil {
		log.Error("Could not initialize the TypedJob Control client..", err)
		return nil, err
	}
	r.jcClient = jcClient
	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	pgxConn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Error("Could not initialize Reconciliator: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	pgxConn.Config().LogLevel = pgx.LogLevelDebug
	r.pgxConn = pgxConn
	queries := dal.New(pgxConn)
	r.db = queries

	if err != nil {
		log.Error("Could not initialize BillJsonDBEntity Creator..", err)
		return nil, err
	}

	return r, nil
}

func (r *Reconciliator) ConsumeSQSEvent(events *events.SQSEvent) error {
	ctx := context.Background()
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
	if billingScheduleMsg.PlanType != billing.PlanTypePrePaidUsage &&
		billingScheduleMsg.PlanType != billing.PlanTypePrePaidCredit {
		log.Error(errors.New(paliq_errors.ErrBillPrePaidReconciliationOnly))
		return nil
	}

	if billingScheduleMsg.BillingStartDate.After(billingScheduleMsg.BillingEndDate) {
		log.Error(errors.New(paliq_errors.ErrBillEndDateBeforeStartDate))
		return nil
	}
	var ownerID string
	if !r.shouldAttemptReconciliation(*billingScheduleMsg, &ownerID) {
		log.Infof(" bill already created..%v", *billingScheduleMsg)
		return nil
	}
	defer r.release(ownerID, *billingScheduleMsg)
	log.Infof("Creating bill now for .., %v", *billingScheduleMsg)
	err = r.reconcileBill(ctx, *billingScheduleMsg)
	if err != nil {
		log.Errorf(" Error creating bill  %v,    %v", *billingScheduleMsg, err)
		if strings.HasPrefix(err.Error(), paliq_errors.BillingErrorType) {
			return nil
		}
		return err
	}

	log.Info("Done with one sqs record for creating bill..")
	return nil
}

func (r *Reconciliator) reconcileBill(ctx context.Context, message entities.BillingScheduleSQSMessage) error {
	companyID := message.CompanyID
	externalCustomerID := message.ExternalCustomerID
	customerID := message.CustomerID
	billingStartDate := message.BillingStartDate
	billingEndDate := message.BillingEndDate
	planID := message.CustomerPlanID
	billingScheduleUID, err := uuid.Parse(*message.BillingScheduleUID)
	if err != nil {
		log.Errorf(" reconcileBill CreateBill: couodnt get billingScheduleUID companyID:%d,planID:%s , %v", *companyID, planID.String(), err)
		return err
	}
	tx, err := r.pgxConn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable, AccessMode: pgx.ReadWrite})
	log.Infof("save: Got transaction")
	if err != nil {
		log.Errorf(" couldn't create transaction: %v", err)
		return err
	}
	defer tx.Rollback(ctx)

	usageBasedBill, _, err := costs.CreateBill(ctx, ctx, tx, r.pgxConn, r.db, companyID, planID,
		customerID, externalCustomerID, billingStartDate, billingEndDate,
		costs.SpoofScheduleID, message.ScheduleProcessed)
	if err != nil { // We have already logged in the CreateBill, but we log here as well to trigger
		// alerts.
		log.Errorf(" reconcileBill CreateBill: companyID:%d,planID:%s , %v", *companyID, planID.String(), err)
		return fmt.Errorf(paliq_errors.BillingErrorType)
	}

	log.Info("reconcileBill CreateBill: companyID:%d,planID:%s , usageBasedBill: %v", *companyID, planID.String(), usageBasedBill.FinalPriceUnits)
	pricingPlan, _ := r.db.GetPricingPlan(ctx, dal.GetPricingPlanParams{
		CompanyID: *companyID,
		Uid:       uuid.NullUUID{Valid: true, UUID: message.PricingPlanID},
	})
	if err != nil {
		log.Errorf(" reconcileBill  GetPricingPlan companyID:%d,planID:%s , %v", *companyID, planID.String(), err)
		return err
	}

	fixedPrepaidCharge := pricingPlan.FixedCharge.Float64
	actualUsed := utils.CentsToDollar(usageBasedBill.FinalPriceUnits)
	leftOver := fixedPrepaidCharge - actualUsed
	leftOverBigFloat := big.NewFloat(leftOver)
	leftOverBigFloat = leftOverBigFloat.Mul(leftOverBigFloat, big.NewFloat(100.00))
	leftOverCents, _ := leftOverBigFloat.Float64()
	centsToAdjustInAdditionalCredits, _ := leftOverBigFloat.Int64()
	if leftOverCents < 0.0 {
		leftOverCents = 0.0
	}
	log.Infof("reconcileBill: companyID:%d,planID:%s , fixedPrepaidCharge:%f,actualUsed:%f, leftOver:%f, leftOverCents:%f",
		*companyID, planID.String(), fixedPrepaidCharge, actualUsed, leftOver, leftOverCents)
	var creditsAndRestriction dal.UpdateCustomerCreditsAndRestrictionParams
	var billReconciliation dal.SetBillReconciliationStatusParams
	if !message.IsFinalReconciliation {
		// We just deduct the actual used from the prepaid plan's credit record.
		// The schedule is not set to fully reconciled. We update the last reconcile date.
		creditsAndRestriction, billReconciliation = getStatusParams(*companyID, customerID, planID, billingScheduleUID, leftOverCents,
			message.ScheduleProcessed, true, false)
		log.Infof("reconcileBill: !IsFinalReconciliation: companyID:%d,planID:%s , fixedPrepaidCharge:%f,actualUsed:%f, leftOver:%f, leftOverCents:%f creditAndRestriction:%v, billReconcililation:%v",
			*companyID, planID.String(), fixedPrepaidCharge, actualUsed, leftOver, leftOverCents, creditsAndRestriction, billReconciliation)

	} else {
		// This should happen only once as we mark the record as fully reconciled.
		// Then we update the amount in the credit record, and also remove the credit restriction
		// on it so its not restricted to this plan if the rollover is set to true.
		creditsAndRestriction, billReconciliation = getStatusParams(*companyID, customerID, planID, billingScheduleUID, leftOverCents,
			message.ScheduleProcessed, !pricingPlan.CreditRollover.Bool, true)
		log.Infof("reconcileBill: IsFinalReconciliation companyID:%d,planID:%s , fixedPrepaidCharge:%f,actualUsed:%f, leftOver:%f, leftOverCents:%f creditAndRestriction:%v, billReconcililation:%v",
			*companyID, planID.String(), fixedPrepaidCharge, actualUsed, leftOver, leftOverCents, creditsAndRestriction, billReconciliation)
	}

	var updateCustomerCreditsParamsArray []dal.UpdateCustomerCreditsParams
	log.Infof("reconcileBill: planID:%v, passing centsToAdjustInAdditionalCredits :%d", planID, -centsToAdjustInAdditionalCredits)
	if centsToAdjustInAdditionalCredits < 0 {
		_, _, leftOverCredits, err := costs.GetCreditsForUpdate(ctx, tx, r.db, companyID, customerID,
			*message.BillingScheduleUID,
			money.New(-centsToAdjustInAdditionalCredits, pricingPlan.Currency),
			true, message.IsFinalReconciliation, message.ScheduleProcessed)
		log.Infof("reconcileBill:GetCreditsForUpdate : companyID:%d,planID:%s , fixedPrepaidCharge:%f,actualUsed:%f, leftOver:%f, leftOverCents:%f creditAndRestriction:%v, billReconcililation:%v leftOverCredits: %v",
			*companyID, planID.String(), fixedPrepaidCharge, actualUsed, leftOver, leftOverCents, creditsAndRestriction, billReconciliation, leftOverCredits)
		if err != nil {
			log.Errorf(" reconcileBill  GetCreditsForUpdate companyID:%d,planID:%s , %v", *companyID, planID.String(), err)
			return err
		}
		for k, v := range leftOverCredits {
			log.Infof("reconcileBill: planID:%v  creditID :%d using credits: %v and updateDate :%v", planID, k, v, v.UpdateDate)
			updateCustomerCreditsParams := dal.UpdateCustomerCreditsParams{
				ID:            k,
				CreditAmount:  *v.CreditAmount,
				DateUpdated:   *v.UpdateDate,
				CompanyID:     *companyID,
				CreditUsed:    sql.NullFloat64{Valid: true, Float64: *v.CreditUsed},
				ReconcileHold: sql.NullFloat64{Valid: true, Float64: *v.ReconcileTotal},
			}
			updateCustomerCreditsParams.ReconcileMap.Set(v.ReconcileMap)
			updateCustomerCreditsParams.CreditUsedMap.Set(v.UseMap)
			updateCustomerCreditsParamsArray = append(updateCustomerCreditsParamsArray, updateCustomerCreditsParams)
		}
	}
	return r.save(ctx, tx, creditsAndRestriction, billReconciliation, updateCustomerCreditsParamsArray, *companyID, message.IsFinalReconciliation, message.CustomerPlanID, message.ScheduleProcessed)
}

func (r *Reconciliator) ShutDown(ctx context.Context) {
	r.pgxConn.Close(ctx)
}

func getStatusParams(companyID int64, customerID, planID, billingScheduleUID uuid.UUID,
	leftOver float64, scheduleProcessed time.Time, restriction, fullyReconciled bool) (
	dal.UpdateCustomerCreditsAndRestrictionParams, dal.SetBillReconciliationStatusParams) {
	creditRestriction := dal.UpdateCustomerCreditsAndRestrictionParams{
		CompanyID:  companyID,
		AccountUid: customerID,
		CreditRestrictionObject: uuid.NullUUID{
			Valid: true,
			UUID:  planID,
		},
		CreditAmount: leftOver,
		Restriction:  restriction,
		DateUpdated:  scheduleProcessed,
	}
	billReconciliation := dal.SetBillReconciliationStatusParams{
		CompanyID:       companyID,
		Uid:             uuid.NullUUID{Valid: true, UUID: billingScheduleUID},
		LastReconciled:  scheduleProcessed,
		FullyReconciled: sql.NullBool{Valid: true, Bool: fullyReconciled},
	}
	return creditRestriction, billReconciliation
}
