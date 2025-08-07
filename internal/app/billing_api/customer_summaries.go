package billing_api

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/Rhymond/go-money"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/billing"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

func (bh *BillingHandler) getCustomerSummaries(ctx context.Context, companyID int64, externalCustomerID string, startDate, endDate time.Time) ([]*entities.BillSummaryRestResponseEntity, error) {
	var summaryBills []*entities.BillSummaryRestResponseEntity
	log.Infof("getCustomerSummaries: companyID:%d, externalCustomerID:%s, startDate:%v , endDate:%v", companyID, externalCustomerID, startDate, endDate)
	bills, err := bh.db.GetCustomersSummaryBills(ctx,
		dal.GetCustomersSummaryBillsParams{
			CompanyID:     companyID,
			ExternalGuid:  sql.NullString{Valid: true, String: externalCustomerID},
			DateCreated:   startDate,
			DateCreated_2: endDate,
		})
	if err != nil {
		log.Errorf("getCustomerSummaries: GetCustomersSummaryBills %v", err)
		return nil, err
	}
	for _, bill := range bills {
		summaryBill := &entities.BillSummaryRestResponseEntity{
			ExternalCustomerID: bill.ExternalGuid.String,
			CustomerName:       bill.Name,
			UID:                bill.Uid.UUID.String(),
			Status:             bill.Status,
			BillingDate:        bill.BillingDate,
			BillNumber:         bill.BillNumber,
			DueDate:            bill.DueDate,
			StartAt:            bill.StartDate,
			EndAt:              bill.EndDate,
			Charges:            utils.CentsToDollar(bill.BillingPriceUnits),
			Credits:            utils.CentsToDollar(bill.CreditsAppliedUnits.Int64),
			Total:              utils.CentsToDollar(bill.FinalPriceUnits + bill.TaxUnits),
			Discount:           utils.CentsToDollar(bill.TotalDiscountUnits.Int64),
			Tax:                utils.CentsToDollar(bill.TaxUnits),
			SubTotal:           utils.CentsToDollar(bill.SubTotalUnits),
			CurrencyCode:       bill.BillingCurrencyCode,
			CurrencySymbol:     money.GetCurrency(strings.ToUpper(bill.BillingCurrencyCode)).Grapheme,
			PlanType:           bill.PricingPlanType.String,
		}
		log.Infof("getCustomerSummaries: summaryBill:%v", bill)
		var billDetail entities.BillJsonDBEntity
		var serviceBillBytes []byte
		if !bill.PricingPlanType.Valid || bill.PricingPlanType.String == billing.PlanTypeRegular {
			serviceBillBytes = bill.ServiceBill.Bytes
		} else {
			accountPlanID, err := uuid.Parse(bill.AccountPlanUid.String)
			if err != nil {
				log.Errorf("getCustomerSummaries:  couldnt get the plan uid for Id %s , got %v", bill.Uid.UUID, err)
			}
			serviceBillBytes = bh.getPrepaidPlanUsage(ctx, companyID, bill.ExternalGuid.String, bill.AccountUid, accountPlanID, bill.StartDate, bill.EndDate)
		}
		if err := json.Unmarshal(serviceBillBytes, &billDetail); err != nil {
			log.Errorf(" getCustomerSummaries: couldnt parse bill detail json for Id %s , for serviceBillBytes:%v  got %v", bill.Uid.UUID, string(serviceBillBytes), err)
			continue
		}
		summaryBill.BilledServices = billing.BuildServiceBillRestEntities(billDetail.BilledServices)
		summaryBills = append(summaryBills, summaryBill)
	}
	return summaryBills, nil
}
