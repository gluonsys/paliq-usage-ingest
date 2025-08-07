package usage_bill_creator

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/dal"
)

func (bc *BillCreator) save(txCtx, dbCtx context.Context, tx pgx.Tx, billingScheduleUID string, bill dal.SaveCustomerBillParams, updateCustomerCreditsParamsArray []dal.UpdateCustomerCreditsParams) (uuid.NullUUID, error) {

	qtx := bc.db.WithTx(tx)
	log.Infof("save: Began transaction")
	uid, err := qtx.SaveCustomerBill(txCtx, bill)

	log.Infof("save: SaveBill")
	if err != nil {
		log.Errorf(" couldn't save  customer bill for companyID: %d,  err: %v", bill.CompanyID, err)
		return uuid.NullUUID{
			Valid: false,
		}, err
	}
	for _, updateCustomerCreditsParams := range updateCustomerCreditsParamsArray {
		err := qtx.UpdateCustomerCredits(txCtx, updateCustomerCreditsParams)
		if err != nil {
			log.Errorf(" couldn't update customer credits: %v,  err: %v", updateCustomerCreditsParams, err)
			return uuid.NullUUID{
				Valid: false,
			}, err
		}
	}
	bsUid, err := uuid.Parse(billingScheduleUID)
	if err != nil {
		log.Errorf(" Could not parse billing schedule id for company: %d, uid:%s, billUid:%v", bill.CompanyID, billingScheduleUID, uid)
	}
	bc.db.SetBillGenerated(txCtx,
		dal.SetBillGeneratedParams{
			CompanyID: bill.CompanyID,
			Uid: uuid.NullUUID{
				Valid: true,
				UUID:  bsUid,
			},
		},
	)
	log.Info("save: Committing the save bill and update credits transaction now..")
	return uid, tx.Commit(txCtx)
}
