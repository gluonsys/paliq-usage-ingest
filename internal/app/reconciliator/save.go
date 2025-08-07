package reconciliator

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/billing"
	"paliq-usage/internal/pkg/dal"
	"time"
)

func (r *Reconciliator) save(ctx context.Context, tx pgx.Tx, creditsAndRestriction dal.UpdateCustomerCreditsAndRestrictionParams,
	billReconciliation dal.SetBillReconciliationStatusParams,
	accountLevelCredits []dal.UpdateCustomerCreditsParams,
	companyID int64,
	isFinalReconciliation bool,
	accountPlanID uuid.UUID,
	lastProcessed time.Time) error {
	log.Infof(" save: companyID: %d planID:%s isFinalReconciliation: %v", companyID, accountPlanID.String(), isFinalReconciliation)
	qtx := r.db.WithTx(tx)
	log.Infof("save: Began transaction plan:%s creditAmount: %f", creditsAndRestriction.CreditRestrictionObject, creditsAndRestriction.CreditAmount)
	err := qtx.UpdateCustomerCreditsAndRestriction(ctx, creditsAndRestriction)

	log.Infof("save: UpdateCustomerCreditsAndRestriction")
	if err != nil {
		log.Errorf(" couldn't save  customer credits and restrictions for companyID: %d, accountId : %s billingScheduleUID: %s err: %v",
			creditsAndRestriction.CompanyID, creditsAndRestriction.AccountUid, creditsAndRestriction.CreditRestrictionObject.UUID, err)
		return err
	}

	err = qtx.SetBillReconciliationStatus(ctx, billReconciliation)
	log.Infof("save: SetBillReconciliationStatus")
	if err != nil {
		log.Errorf(" couldn't save  customer Bill reconciliation for companyID: %d, billingScheduleUID: %s err: %v",
			billReconciliation.CompanyID, billReconciliation.Uid.UUID, err)
		return err
	}
	for _, updateCustomerCreditsParams := range accountLevelCredits {
		log.Infof("updateCustomerCreditsParams:  id:%s, amount:%f", updateCustomerCreditsParams.ID, updateCustomerCreditsParams.CreditAmount)
		err := qtx.UpdateCustomerCredits(ctx, updateCustomerCreditsParams)
		if err != nil {
			log.Errorf(" couldn't update customer account level credits: %v,  err: %v", updateCustomerCreditsParams, err)
			return err
		}
	}
	if isFinalReconciliation {
		err = qtx.UpdateAccountPlanStatus(ctx, dal.UpdateAccountPlanStatusParams{
			CompanyID:   companyID,
			Uid:         uuid.NullUUID{Valid: true, UUID: accountPlanID},
			Status:      billing.PlanStatusEnded,
			DateUpdated: lastProcessed,
		})
		if err != nil {
			log.Errorf(" error while updateCustomerPlan: UpdateAccountPlanStatus %v", err)
			return err
		}
	}
	log.Info("save: Committing the save transaction now..")
	return tx.Commit(ctx)
}
