package billing_api

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/Rhymond/go-money"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/costs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

func (bh *BillingHandler) getToDateUnBilledPerPlan(writer http.ResponseWriter, request *http.Request) {
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" v1GetCustomerServiceUsageCostDetail: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	externalCustomerID := chi.URLParam(request, customerIdParam)
	log.Debugf("got externalCustomerID param %s", externalCustomerID)
	planID := chi.URLParam(request, planIDParam)
	log.Debugf("got planID param %s", planID)

	if strings.TrimSpace(externalCustomerID) == "" {
		log.Errorf("Missing externalCustomerID for Company: %d ", companyID)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(planID) == "" {
		log.Errorf("Missing planID for Company: %d ", companyID)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	customer, err := bh.db.GetCustomerByExternalID(request.Context(),
		dal.GetCustomerByExternalIDParams{
			CompanyID:    companyID,
			ExternalGuid: sql.NullString{Valid: true, String: strings.TrimSpace(externalCustomerID)},
		})
	if err != nil {
		log.Errorf(" Could not load customer for companyId:%d, externalID:%s, plandID:%s, %v", companyID, externalCustomerID, planID, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	planUID, err := uuid.Parse(planID)
	if err != nil {
		log.Errorf(" pland id invalid format for companyId:%d, externalID:%s, planID:%s", companyID, externalCustomerID, planID)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	now := time.Now()
	billWindow, err := bh.makeBillWindow(request.Context(), now, companyID, customer, planUID)
	if err != nil {
		log.Errorf(" Could not make Bill Window for companyId:%d, externalID:%s, plandID:%s, %v", companyID, externalCustomerID, planID, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	billResponse := entities.BillDetailRestResponseEntity{}
	var totalTax, totalDiscount, totalCharges, totalCredits, totalSubTotal, totalTotal int64
	tx, err := bh.pgxConn.BeginTx(request.Context(), pgx.TxOptions{IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadOnly})
	log.Infof("save: Got transaction")
	if err != nil {
		log.Errorf(" couldn't create transaction: %v", err)
		return
	}
	defer tx.Rollback(request.Context())

	bill, _, err := costs.CreateBill(request.Context(), request.Context(), tx, bh.pgxConn, bh.db,
		&companyID, planUID, customer.Uid.UUID, externalCustomerID,
		billWindow.StartAt, billWindow.EndAt, costs.SpoofScheduleID, now)
	if err != nil {
		log.Errorf(" couldn't get get bill params for companyID: %d , ExternalCustomerID:%s PlanID:%s StartDate: %v, endDate: %v", companyID, externalCustomerID, planID, billWindow.StartAt, billWindow.EndAt)
	}
	err = tx.Commit(request.Context())
	if err != nil {
		log.Errorf(" couldnt commit transaction for latest bill for companyID: %d , ExternalCustomerID:%s PlanID:%s StartDate: %v, endDate: %v , err: %v", companyID, externalCustomerID, planID, billWindow.StartAt, billWindow.EndAt, err)
	}
	billBytes, _ := json.Marshal(bill)
	log.Infof("CreateBill:bill :%v", string(billBytes))
	var billDetail entities.BillJsonDBEntity
	json.Unmarshal(bill.ServiceBill.Bytes, &billDetail)

	billResponse.CurrencyCode = bill.BillingCurrencyCode
	log.Infof("billResponse.CurrencyCode: %s", bill.BillingCurrencyCode)
	billResponse.CurrencySymbol = money.GetCurrency(strings.ToUpper(bill.BillingCurrencyCode)).Grapheme
	billResponse.StartAt = billWindow.StartAt
	billResponse.EndAt = billWindow.EndAt
	billResponse.BillingDate = &now
	billResponse.DueDate = now.AddDate(0, 0, 30)
	billResponse.ExternalCustomerID = externalCustomerID
	totalTax = totalTax + bill.TaxUnits
	totalDiscount = totalDiscount + bill.TotalDiscountUnits.Int64
	totalCharges = totalCharges + bill.BillingPriceUnits
	totalCredits = totalCredits + bill.CreditsAppliedUnits.Int64
	totalSubTotal = totalSubTotal + (bill.BillingPriceUnits - bill.TotalDiscountUnits.Int64 - bill.CreditsAppliedUnits.Int64)
	totalTotal = totalTotal + (bill.BillingPriceUnits - bill.TotalDiscountUnits.Int64 - bill.CreditsAppliedUnits.Int64 + bill.TaxUnits)
	var salesTaxPercentage, discountPercentage float64
	bill.SalesTaxPercent.AssignTo(&salesTaxPercentage)
	bill.DiscountPercent.AssignTo(&discountPercentage)
	billResponse.SalesTaxPercent = salesTaxPercentage
	billResponse.DiscountPercent = discountPercentage
	mergeBilledServices(&billResponse, billDetail.BilledServices)
	mergeAppliedCredits(&billResponse, billDetail.Credits)
	billResponse.BillingEmail = customer.InvoiceEmail.String
	billResponse.PlanName = &bill.AccountPlanName.String
	billResponse.CustomerName = customer.Name

	billResponse.Tax = utils.CentsToDollar(totalTax)
	billResponse.Discount = utils.CentsToDollar(totalDiscount)
	billResponse.Charges = utils.CentsToDollar(totalCharges)
	billResponse.Credits = utils.CentsToDollar(totalCredits)
	billResponse.SubTotal = utils.CentsToDollar(totalSubTotal)
	billResponse.Total = utils.CentsToDollar(totalTotal)

	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = billResponse
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}

func (bh *BillingHandler) makeBillWindow(ctx context.Context, now time.Time, companyID int64, customer dal.GetCustomerByExternalIDRow, planUID uuid.UUID) (entities.TimeWindow, error) {
	customerActivePricingPlan, err := bh.db.GetCustomerActivePricingPlan(ctx,
		dal.GetCustomerActivePricingPlanParams{
			CompanyID: companyID,
			Uid:       customer.Uid,
			Uid_2:     uuid.NullUUID{UUID: planUID, Valid: true},
		},
	)
	if err != nil {
		return entities.TimeWindow{}, err
	}
	start := utils.RoundDownToMonthStart(now, 1, utils.DefaultTimeZone)
	end := now

	// default BillingDurationMonths is 1.
	if customerActivePricingPlan.BillingDurationMonths.Valid && customerActivePricingPlan.BillingDurationMonths.Int32 > 1 {
		billingScheduleEntries, err := bh.db.GetCustomerBillingScheduleByCompanyCustomerAccountPlan(ctx,
			dal.GetCustomerBillingScheduleByCompanyCustomerAccountPlanParams{
				CompanyID:      companyID,
				CustomerPlanID: planUID,
			})
		if err != nil {
			return entities.TimeWindow{}, err
		}
		for i, billingScheduleEntry := range billingScheduleEntries {
			if now.After(billingScheduleEntry.BillingStartDate) && now.Before(billingScheduleEntry.BillingEndDate) {
				start = billingScheduleEntry.BillingStartDate
				break
			} else if now.After(billingScheduleEntry.BillingEndDate) {
				start = billingScheduleEntry.BillingEndDate.Add(1 * time.Second)
			} else if i == 0 && now.Before(billingScheduleEntry.BillingStartDate) {
				start = utils.RoundDownToMonthStart(now, 1, utils.DefaultTimeZone).AddDate(0, -int(customerActivePricingPlan.BillingDurationMonths.Int32)+1, 0)
			}
		}
	}
	billWindow := entities.TimeWindow{StartAt: start, EndAt: end}
	return billWindow, nil
}

func mergeBilledServices(billResponse *entities.BillDetailRestResponseEntity, in []*entities.ServiceBillDBEntity) {

}

func mergeAppliedCredits(billResponse *entities.BillDetailRestResponseEntity, in []entities.CreditAppliedDBEntity) {

}
