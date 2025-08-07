package costs

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/Rhymond/go-money"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"math/big"
	"paliq-usage/internal/pkg/billing"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/dal/paliq"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"time"
)

const (
	SpoofScheduleID = "spoof_schedule_id"
)

type CreditUpdateInfo struct {
	ReconcileMap   map[string]entities.CreditUsedDate
	UseMap         map[string]entities.CreditUsedDate
	ReconcileTotal *float64
	CreditAmount   *float64
	CreditUsed     *float64
	UpdateDate     *time.Time
}

func CreateBillPerAccountPlan(txCtx, dbCtx context.Context, tx pgx.Tx, pgx *pgx.Conn, dbase *dal.Queries, companyID *int64, planID, customerID uuid.UUID, externalCustomerID string, billingStartDate, billingEndDate time.Time, scheduleID string, processTime time.Time, customerPlanData []byte) (dal.SaveCustomerBillParams, []dal.UpdateCustomerCreditsParams, error) {
	var customerPlan entities.CustomerAccountPlan
	err := json.Unmarshal(customerPlanData, &customerPlan)
	if err != nil {
		log.Errorf("CreateBillPerAccountPlan: company:%d, customer:%s, plan:%s, err:%v", companyID, customerID.String(), string(customerPlanData), err)
		return dal.SaveCustomerBillParams{}, nil, err
	}
	now := time.Now()
	log.Infof("CustomerPlan: %v", customerPlan)
	log.Infof("BillingCurrency:%s", customerPlan.BillingCurrency)

	serviceIDToServiceDetail, err := paliq.GetServiceIDToServiceDetailMap(dbCtx, dbase, *companyID)
	if err != nil {
		log.Errorf(" v1GetCustomerServiceUsageCostDetail: getServiceIDToServiceDetailMap..%v", err)
		return dal.SaveCustomerBillParams{}, nil, err
	}
	meterKeyToMeterDetail, err := paliq.GetMeterKeyToMeterDetailMap(dbCtx, dbase, *companyID)
	if err != nil {
		log.Errorf(" v1GetCustomerServiceUsageCostDetail: getMeterKeyToMeterDetailMap..%v", err)
		return dal.SaveCustomerBillParams{}, nil, err
	}

	var plansPricing []entities.PlanPricing
	if err := json.Unmarshal(customerPlan.PlanJson.Bytes, &plansPricing); err != nil {
		log.Errorf(" couldn't read plan json for companyID:%d, customerID:%v, planId:%v", companyID, customerID, planID)
		return dal.SaveCustomerBillParams{}, nil, err
	}
	var salesTaxPercentage, discountPercentage float64
	var salesTaxPercentageBigFloat, discountPercentageBigFloat *big.Float
	log.Infof("customerPlan: %v", customerPlan)
	log.Infof("customerPlan.SalesTaxPercent: %v", customerPlan.SalesTaxPercent)
	customerPlan.SalesTaxPercent.AssignTo(&salesTaxPercentage)
	customerPlan.DiscountPercent.AssignTo(&discountPercentage)
	salesTaxPercentageBigFloat = big.NewFloat(salesTaxPercentage)
	discountPercentageBigFloat = utils.GetDiscountFactor(discountPercentage)

	log.Infof("salesTaxPercentageFLOT:%v", salesTaxPercentageBigFloat)
	log.Infof("discountPercentageBigFloat:%v", discountPercentageBigFloat)
	bill := entities.BillJsonDBEntity{}
	bill.StartAt = billingStartDate
	bill.EndAt = billingEndDate
	billingPrice := int64(0)
	totalDiscount := int64(0)
	totalSalesTax := int64(0)
	var serviceBills []*entities.ServiceBillDBEntity
	for _, planPricing := range plansPricing {
		serviceBill := &entities.ServiceBillDBEntity{}
		var meterBills []*entities.MeterBillDBEntity
		serviceBill.ServiceName = serviceIDToServiceDetail[planPricing.ServiceUID.String()].Name
		serviceBill.ServiceUID = planPricing.ServiceUID.String()
		serviceCost := int64(0)
		serviceDiscount := int64(0)
		for _, meterPricing := range planPricing.MetersPricing {
			meterBill := &entities.MeterBillDBEntity{}
			meterBill.MeterName = meterKeyToMeterDetail[meterPricing.MetricKey].Name
			meterUsage, err := dbase.GetCustomerMeterUsage(dbCtx, dal.GetCustomerMeterUsageParams{
				CompanyID:          *companyID,
				ExternalCustomerID: externalCustomerID,
				MeterKey:           meterPricing.MetricKey,
				StartDate:          billingStartDate,
				EndDate:            billingEndDate,
			})
			if err != nil {
				log.Errorf("GetCustomerMeterUsage for company,service,meter_name,meter_key,externalCustomerID,StartDate,EndDate: %d, %v, %s, %s , %s, %v, %v, %v ", *companyID, planPricing.ServiceUID, meterPricing.MetricName, meterPricing.MetricKey, externalCustomerID, billingStartDate, billingEndDate, err)
				meterUsage = 0.0
			}
			meterBill.MeterUsage = meterUsage
			preDiscountCost, effectiveCost, _, allowanceSum, groupedAllowances, err := CalculatePerPlan(dbCtx, dbase, pgx, *companyID, externalCustomerID, meterUsage, meterPricing, discountPercentageBigFloat, customerPlan.BillingCurrency)
			if err != nil {
				log.Errorf(" CalculatePerPlan: %v", err)
				return dal.SaveCustomerBillParams{AccountPlanName: sql.NullString{String: customerPlan.Name, Valid: true}}, nil, err
			}
			meterBill.Allowance = allowanceSum
			meterBill.GroupedAllowances = groupedAllowances
			discountAmount, _ := preDiscountCost.Subtract(&effectiveCost)
			billingPrice = billingPrice + preDiscountCost.Amount()
			totalDiscount = totalDiscount + discountAmount.Amount()
			meterBill.Charges = preDiscountCost.Amount()
			meterBill.Discount = discountAmount.Amount()
			serviceCost = serviceCost + preDiscountCost.Amount()
			serviceDiscount = serviceDiscount + discountAmount.Amount()
			meterBills = append(meterBills, meterBill)
		}
		serviceBill.BilledMeters = meterBills
		serviceCostMoney := money.New(serviceCost, customerPlan.Currency)
		serviceDiscountMoney := money.New(serviceDiscount, customerPlan.Currency)
		serviceBill.Charges = serviceCostMoney.Amount()
		serviceBill.Discount = serviceDiscountMoney.Amount()
		serviceBills = append(serviceBills, serviceBill)
	}
	billingPriceMoney := money.New(billingPrice, customerPlan.Currency)
	totalDiscountMoney := money.New(totalDiscount, customerPlan.Currency)
	finalPriceMoney, _ := billingPriceMoney.Subtract(totalDiscountMoney)
	var creditsUsed int64
	var appliedCredits []entities.CreditAppliedDBEntity
	var updatedCreditInfo map[int64]*CreditUpdateInfo
	// Get what can be adjusted in credits.
	if customerPlan.PlanType == billing.PlanTypePrePaidCredit ||
		customerPlan.PlanType == billing.PlanTypePrePaidUsage {
		creditsUsed, appliedCredits, updatedCreditInfo, err = 0, nil, nil, nil
	} else {
		creditsUsed, appliedCredits, updatedCreditInfo, err = GetCreditsForUpdate(txCtx, tx, dbase, companyID, customerID, scheduleID, finalPriceMoney, false, false, processTime)
	}
	if err != nil {
		return dal.SaveCustomerBillParams{AccountPlanName: sql.NullString{String: customerPlan.Name, Valid: true}}, nil, err
	}
	creditsUsedMoney := money.New(creditsUsed, customerPlan.Currency)
	finalPriceMoney, _ = finalPriceMoney.Subtract(creditsUsedMoney)
	bill.Charges = billingPrice
	bill.Discount = totalDiscount
	bill.SubTotal = billingPrice - totalDiscount - creditsUsed
	totalSalesTax, bill.SalesTaxPercent = calculateSalesTax(bill.SubTotal, customerPlan.SalesTaxPercent)
	bill.Tax = bill.Tax + totalSalesTax
	bill.Total = bill.SubTotal + bill.Tax
	bill.BilledServices = serviceBills

	if len(appliedCredits) > 0 {
		bill.Credits = appliedCredits
	}

	paymentTermDays, err := strconv.Atoi(customerPlan.PaymentTerms)
	if err != nil {
		paymentTermDays = 30
	}
	saveBill := dal.SaveCustomerBillParams{
		CompanyID: *companyID, AccountUid: customerID,
		StartDate:           billingStartDate,
		EndDate:             billingEndDate,
		BillingPriceUnits:   billingPrice,
		SubTotalUnits:       bill.SubTotal,
		TotalDiscountUnits:  sql.NullInt64{Valid: true, Int64: totalDiscount},
		TaxUnits:            bill.Tax,
		FinalPriceUnits:     finalPriceMoney.Amount(),
		CreditsAppliedUnits: sql.NullInt64{Valid: true, Int64: creditsUsed},
		CreatedBy:           0,
		LastUpdatedBy:       0,
		DateCreated:         now,
		DateUpdated:         now,
		SalesTaxPercent:     customerPlan.SalesTaxPercent,
		DiscountPercent:     customerPlan.DiscountPercent,
		AccountPlanName:     sql.NullString{String: customerPlan.Name, Valid: true},
		AccountPlanUid:      sql.NullString{Valid: true, String: planID.String()},
		PricingPlanUid:      sql.NullString{String: customerPlan.PlanID.String(), Valid: true},
		BillingCurrencyCode: customerPlan.BillingCurrency,
		BillingDate:         now,
		DueDate:             now.AddDate(0, 0, paymentTermDays),
	}
	saveBill.ServiceBill.Set(bill)
	serviceBillJson, err := json.Marshal(bill)
	if err != nil {
		log.Errorf(" could not marshal json")
		return dal.SaveCustomerBillParams{AccountPlanName: sql.NullString{String: customerPlan.Name, Valid: true}}, nil, err
	} else {
		log.Infof(" billJson: %s", string(serviceBillJson))
	}

	var updateCustomerCreditsParamsArray []dal.UpdateCustomerCreditsParams
	for k, v := range updatedCreditInfo {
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

	return saveBill, updateCustomerCreditsParamsArray, nil
}

func CreateBill(txCtx, dbCtx context.Context, tx pgx.Tx, pgx *pgx.Conn, dbase *dal.Queries, companyID *int64, planID, customerID uuid.UUID, externalCustomerID string, billingStartDate, billingEndDate time.Time, scheduleID string, processTime time.Time) (dal.SaveCustomerBillParams, []dal.UpdateCustomerCreditsParams, error) {
	customerPlan, err := dbase.GetCustomerActivePricingPlan(dbCtx,
		dal.GetCustomerActivePricingPlanParams{
			CompanyID: *companyID,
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
		log.Errorf(" GetCustomerActivePricingPlan: %v", err)
		return dal.SaveCustomerBillParams{}, nil, err
	} else {
		log.Infof("GetCustomerActivePricingPlan: planName: %s", customerPlan.Name)
	}
	customerPlanData, err := json.Marshal(customerPlan)
	if err != nil {
		log.Errorf(" GetCustomerActivePricingPlan: couldnt make customerPlanData:%v  %v", customerPlan, err)
		return dal.SaveCustomerBillParams{}, nil, err
	}
	return CreateBillPerAccountPlan(txCtx, dbCtx, tx, pgx, dbase, companyID, planID,
		customerID, externalCustomerID, billingStartDate, billingEndDate,
		scheduleID, processTime,
		customerPlanData)
}

func GetCreditsForUpdate(txCtx context.Context, tx pgx.Tx, dbase *dal.Queries, companyID *int64, customerID uuid.UUID,
	scheduleID string, finalPriceMoney *money.Money, isReconcileType, isFinalReconciliation bool, processedDate time.Time) (int64,
	[]entities.CreditAppliedDBEntity, map[int64]*CreditUpdateInfo, error) {
	qtx := dbase.WithTx(tx)
	credits, err := qtx.GetLockedApplicableCreditsByCustomer(txCtx, dal.GetLockedApplicableCreditsByCustomerParams{
		CompanyID:  *companyID,
		AccountUid: customerID,
	})
	if err != nil {
		log.Errorf(" GetLockedApplicableCreditsByCustomer: %v", err)
		return 0, nil, nil, err
	}
	creditUpdateInfoMaps := make(map[int64]*CreditUpdateInfo)
	var appliedCredits []entities.CreditAppliedDBEntity
	creditsNeeded := finalPriceMoney.Amount()
	totalCreditsUsed := int64(0)
	for _, credit := range credits {
		if creditsNeeded == 0 { // If no credit needed any more we break out of the loop.
			break
		}
		specificCreditUsed := credit.CreditUsed.Float64
		reconcileHold := credit.ReconcileHold.Float64
		creditAmount := credit.CreditAmount
		creditUpdateInfo := &CreditUpdateInfo{CreditUsed: &specificCreditUsed, CreditAmount: &creditAmount, ReconcileTotal: &reconcileHold}
		creditUpdateInfoMaps[credit.ID] = creditUpdateInfo

		if credit.CreditAmount == 0 {
			log.Infof("CreditUpdateDate using existing %d , date:%v, processedDate:%v", credit.ID, credit.DateUpdated, processedDate)
			creditUpdateInfo.UpdateDate = &credit.DateUpdated
		} else {
			log.Infof("CreditUpdateDate using processdate %d , date:%v, processedDate:%v", credit.ID, credit.DateUpdated, processedDate)
			creditUpdateInfo.UpdateDate = &processedDate
		}

		var reconcileHoldMap, useMap map[string]entities.CreditUsedDate
		err = json.Unmarshal(credit.ReconcileMap.Bytes, &reconcileHoldMap)
		if err != nil {
			log.Errorf(" GetLockedApplicableCreditsByCustomer: json.Unmarshal reconcileHoldMap  companyID:%d, customer:%s , plan:%s %v", companyID, customerID.String(), scheduleID, err)
			return 0, nil, nil, err
		}
		creditUpdateInfo.ReconcileMap = reconcileHoldMap
		err = json.Unmarshal(credit.CreditUsedMap.Bytes, &useMap)
		if err != nil {
			log.Errorf(" GetLockedApplicableCreditsByCustomer: json.Unmarshal useMap  companyID:%d, customer:%s , plan:%s %v", companyID, customerID.String(), scheduleID, err)
			return 0, nil, nil, err
		}
		creditUpdateInfo.UseMap = useMap
		creditAvailable := int64(credit.CreditAmount)
		if isReconcileType { // Since reconciliation is a hold, and it happens periodically over the same billing cycle,
			// we should take into account the previously held amount for that scheduleID.
			creditAvailable = creditAvailable + getReconcileHoldForScheduleID(scheduleID, reconcileHoldMap)
		}
		leftOverCredit := creditAvailable
		creditsNeeded = creditsNeeded - creditAvailable
		if creditsNeeded >= 0 {
			leftOverCredit = int64(0)
			creditUsed := creditAvailable
			updateCreditMaps(creditUsed, scheduleID, isReconcileType, isFinalReconciliation,
				reconcileHoldMap, useMap, processedDate, &reconcileHold, &specificCreditUsed)
			totalCreditsUsed = totalCreditsUsed + creditUsed
		} else {
			leftOverCredit = -creditsNeeded
			creditUsed := creditAvailable - leftOverCredit
			updateCreditMaps(creditUsed, scheduleID, isReconcileType, isFinalReconciliation,
				reconcileHoldMap, useMap, processedDate, &reconcileHold, &specificCreditUsed)
			totalCreditsUsed = totalCreditsUsed + creditUsed
			creditsNeeded = 0
		}
		*creditUpdateInfo.CreditAmount = float64(leftOverCredit)
		appliedCredits = append(appliedCredits, entities.CreditAppliedDBEntity{
			Amount:     creditAvailable - leftOverCredit,
			CreditName: credit.CreditName,
			CreditId:   credit.ID,
		})
	}
	return totalCreditsUsed, appliedCredits, creditUpdateInfoMaps, nil
}

func getReconcileHoldForScheduleID(scheduleID string, reconcileHoldMap map[string]entities.CreditUsedDate) int64 {
	reconcileHold, found := reconcileHoldMap[scheduleID]
	if !found {
		return int64(0)
	}
	return reconcileHold.Amount
}

func updateCreditMaps(creditUsed int64, scheduleID string, isReconcileType, isFinalReconciliation bool, reconcileHoldMap, useMap map[string]entities.CreditUsedDate, processedDate time.Time, reconcileHold, totalCreditUsed *float64) {
	if !isReconcileType {
		updateCreditUseMap(creditUsed, scheduleID, useMap, processedDate)
		*totalCreditUsed = *totalCreditUsed + float64(creditUsed)
	} else {
		updateReconcileUseMap(creditUsed, scheduleID, isFinalReconciliation,
			reconcileHoldMap, useMap, processedDate, reconcileHold, totalCreditUsed)
	}
}

func updateCreditUseMap(creditUsed int64, scheduleID string, useMap map[string]entities.CreditUsedDate, processedDate time.Time) {
	useMap[scheduleID] = entities.CreditUsedDate{Amount: creditUsed, UsedDate: processedDate}
}

func updateReconcileUseMap(creditUsed int64, scheduleID string, isFinalReconciliation bool, reconcileHoldMap, useMap map[string]entities.CreditUsedDate, processedDate time.Time, reconcileHold, totalCreditUsed *float64) {
	if isFinalReconciliation {
		*reconcileHold = *reconcileHold - float64(getReconcileHoldForScheduleID(scheduleID, reconcileHoldMap))
		updateMapsForFinalReconciliation(creditUsed, scheduleID,
			reconcileHoldMap, useMap, processedDate, reconcileHold, totalCreditUsed)
		*totalCreditUsed = *totalCreditUsed + float64(creditUsed)
	} else {
		*reconcileHold = *reconcileHold + float64(creditUsed) - float64(getReconcileHoldForScheduleID(scheduleID, reconcileHoldMap))
		reconcileHoldMap[scheduleID] = entities.CreditUsedDate{Amount: creditUsed, UsedDate: processedDate}
	}
}

func updateMapsForFinalReconciliation(creditUsed int64, scheduleID string, reconcileHoldMap, useMap map[string]entities.CreditUsedDate, processedDate time.Time, reconcileHold, totalCreditUsed *float64) {
	useMap[scheduleID] = entities.CreditUsedDate{Amount: creditUsed, UsedDate: processedDate}
	delete(reconcileHoldMap, scheduleID)
}

func calculateSalesTax(subTotal int64, salesTaxPercent pgtype.Numeric) (int64, float64) {
	subTotalBigFloat := big.NewFloat(float64(subTotal))
	var salesTaxPercentFloat float64
	salesTaxPercent.AssignTo(&salesTaxPercentFloat)
	salesTaxBigFloat := big.NewFloat(salesTaxPercentFloat)
	// since already stored as /100. ( 1.14% stored as 0.0114 and so on)
	// we simply multiply by the subTotal to get the sales tax.
	salesTaxBigFloat.Mul(salesTaxBigFloat, subTotalBigFloat)
	salesTaxCents, _ := salesTaxBigFloat.Int64()
	return salesTaxCents, salesTaxPercentFloat
}
