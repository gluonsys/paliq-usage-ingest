package billing_api

import (
	"context"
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

func (bh *BillingHandler) getAllCustomersSummaries(ctx context.Context, companyID int64, startDate, endDate time.Time) ([]*entities.BillSummaryRestResponseEntity, error) {
	var summaryBills []*entities.BillSummaryRestResponseEntity
	bills, err := bh.db.GetAllCustomersSummaryBills(ctx,
		dal.GetAllCustomersSummaryBillsParams{
			CompanyID:     companyID,
			DateCreated:   startDate,
			DateCreated_2: endDate,
		})
	if err != nil {
		return nil, err
	}

	log.Infof(" getAllCustomersSummaries: got %d records", len(bills))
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
			CurrencyCode:       bill.BillingCurrencyCode,
			SubTotal:           utils.CentsToDollar(bill.SubTotalUnits),
			CurrencySymbol:     money.GetCurrency(strings.ToUpper(bill.BillingCurrencyCode)).Grapheme,
			PlanType:           bill.PricingPlanType.String,
		}
		var billDetail entities.BillJsonDBEntity
		var serviceBillBytes []byte
		if !bill.PricingPlanType.Valid || bill.PricingPlanType.String == billing.PlanTypeRegular {
			serviceBillBytes = bill.ServiceBill.Bytes
		} else {
			accountPlanID, err := uuid.Parse(bill.AccountPlanUid.String)
			if err != nil {
				log.Errorf("getAllCustomersSummaries:  couldnt get the plan uid for Id %s , got %v", bill.Uid.UUID, err)
			}
			serviceBillBytes = bh.getPrepaidPlanUsage(ctx, companyID, bill.ExternalGuid.String, bill.AccountUid, accountPlanID, bill.StartDate, bill.EndDate)
		}
		if err := json.Unmarshal(serviceBillBytes, &billDetail); err != nil {
			log.Errorf(" getAllCustomersSummaries: couldnt parse bill detail json for Id %s , got %v", bill.Uid.UUID, err)
			continue
		}
		summaryBill.BilledServices = billing.BuildServiceBillRestEntities(billDetail.BilledServices)
		summaryBills = append(summaryBills, summaryBill)
	}
	return summaryBills, nil
}
