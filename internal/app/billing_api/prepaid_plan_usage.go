package billing_api

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/costs"
	"paliq-usage/internal/pkg/dal"
	"time"
)

func (bh *BillingHandler) getPrepaidPlanUsage(ctx context.Context, companyID int64, externalCustomerID string, customerID, planID uuid.UUID, startDate, endDate time.Time) []byte {
	tx, err := bh.pgxConn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadOnly})
	log.Infof("save: Got transaction")
	if err != nil {
		log.Errorf(" couldn't create transaction: %v", err)
		return []byte{}
	}

	customerPlan, err := bh.db.GetCustomerPricingPlan(ctx,
		dal.GetCustomerPricingPlanParams{
			CompanyID: companyID,
			Uid: uuid.NullUUID{
				UUID:  customerID,
				Valid: true,
			},
			Uid_2: uuid.NullUUID{
				Valid: true,
				UUID:  planID,
			},
		})
	if err != nil {
		log.Errorf(" GetCustomerPricingPlan: %v", err)
		return nil
	} else {
		log.Infof("GetCustomerPricingPlan: planName: %s", customerPlan.Name)
	}
	customerPlanData, err := json.Marshal(customerPlan)
	if err != nil {
		log.Errorf(" GetCustomerPricingPlan: couldnt make customerPlanData:%v  %v", customerPlan, err)
		return nil
	}

	usageBasedBill, _, _ := costs.CreateBillPerAccountPlan(ctx, ctx, tx, bh.pgxConn, bh.db, &companyID, planID,
		customerID, externalCustomerID, startDate, endDate, costs.SpoofScheduleID, time.Now(), customerPlanData)
	err = tx.Commit(ctx)
	if err != nil {
		log.Errorf("getPrepaidPlanUsage: couldn't commit transaction: %v", err)
	}
	return usageBasedBill.ServiceBill.Bytes
}
