package costs

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/Rhymond/go-money"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"math/big"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/dal/paliq"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"time"
)

func CreatePrepaidBill(dbCtx context.Context, dbase *dal.Queries, companyID *int64, planID, customerID uuid.UUID, externalCustomerID string, billingStartDate, billingEndDate time.Time) (dal.SaveCustomerBillParams, []dal.UpdateCustomerCreditsParams, error) {
	now := time.Now()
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
	log.Infof("CustomerPlan: %v", customerPlan)
	log.Infof("BillingCurrency:%s", customerPlan.BillingCurrency)
	if err != nil {
		log.Errorf(" GetCustomerActivePricingPlan: %v", err)
		return dal.SaveCustomerBillParams{CompanyID: *companyID, AccountUid: customerID, PricingPlanUid: sql.NullString{Valid: true, String: customerPlan.PlanID.String()}, AccountPlanUid: sql.NullString{Valid: true, String: customerPlan.AccountPlanUid.UUID.String()}}, nil, err
	} else {
		log.Infof("GetCustomerActivePricingPlan: planName: %s", customerPlan.Name)
	}

	serviceIDToServiceDetail, err := paliq.GetServiceIDToServiceDetailMap(dbCtx, dbase, *companyID)
	if err != nil {
		log.Errorf(" v1GetCustomerServiceUsageCostDetail: getServiceIDToServiceDetailMap..%v", err)
		return dal.SaveCustomerBillParams{CompanyID: *companyID, AccountUid: customerID, PricingPlanUid: sql.NullString{Valid: true, String: customerPlan.PlanID.String()}, AccountPlanUid: sql.NullString{Valid: true, String: customerPlan.AccountPlanUid.UUID.String()}}, nil, err
	}
	meterKeyToMeterDetail, err := paliq.GetMeterKeyToMeterDetailMap(dbCtx, dbase, *companyID)
	if err != nil {
		log.Errorf(" v1GetCustomerServiceUsageCostDetail: getMeterKeyToMeterDetailMap..%v", err)
		return dal.SaveCustomerBillParams{CompanyID: *companyID, AccountUid: customerID, PricingPlanUid: sql.NullString{Valid: true, String: customerPlan.PlanID.String()}, AccountPlanUid: sql.NullString{Valid: true, String: customerPlan.AccountPlanUid.UUID.String()}}, nil, err
	}

	var plansPricing []entities.PlanPricing
	if err := json.Unmarshal(customerPlan.PlanJson.Bytes, &plansPricing); err != nil {
		log.Errorf(" couldn't read plan json for companyID:%d, customerID:%v, planId:%v", companyID, customerID, planID)
		return dal.SaveCustomerBillParams{CompanyID: *companyID, AccountUid: customerID, PricingPlanUid: sql.NullString{Valid: true, String: customerPlan.PlanID.String()}, AccountPlanUid: sql.NullString{Valid: true, String: customerPlan.AccountPlanUid.UUID.String()}}, nil, err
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
			var groupedAllowances []entities.GroupedAllowance
			preDiscountCost, effectiveCost, allowanceSum := money.New(0, "USD"), money.New(0, "USD"), 0.0

			meterBill.Allowance = allowanceSum
			meterBill.GroupedAllowances = groupedAllowances
			discountAmount, _ := preDiscountCost.Subtract(effectiveCost)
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
	billingPriceMoneyBigFloat := big.NewFloat(customerPlan.FixedCharge.Float64)
	billingPriceMoneyBigFloat.Mul(billingPriceMoneyBigFloat, utils.HundredBigFloat) // Convert Dollars to Cents
	billingPriceMoneyFloat, _ := billingPriceMoneyBigFloat.Int64()
	billingPriceMoney := money.New(billingPriceMoneyFloat, customerPlan.Currency)
	totalDiscountMoney := money.New(0, customerPlan.Currency)
	finalPriceMoney, _ := billingPriceMoney.Subtract(totalDiscountMoney)

	creditsUsedMoney := money.New(0, customerPlan.Currency)
	finalPriceMoney, _ = finalPriceMoney.Subtract(creditsUsedMoney)
	bill.Charges = billingPrice
	bill.Discount = totalDiscount
	bill.SubTotal = billingPrice - totalDiscount
	totalSalesTax, bill.SalesTaxPercent = calculateSalesTax(bill.SubTotal, customerPlan.SalesTaxPercent)
	bill.Tax = bill.Tax + totalSalesTax
	bill.Total = bill.SubTotal + bill.Tax
	bill.BilledServices = serviceBills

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
		CreditsAppliedUnits: sql.NullInt64{Valid: true, Int64: 0},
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
		return dal.SaveCustomerBillParams{CompanyID: *companyID, AccountUid: customerID, PricingPlanUid: sql.NullString{Valid: true, String: customerPlan.PlanID.String()}, AccountPlanUid: sql.NullString{Valid: true, String: customerPlan.AccountPlanUid.UUID.String()}}, nil, err
	} else {
		log.Infof(" billJson: %s", string(serviceBillJson))
	}

	var updateCustomerCreditsParamsArray []dal.UpdateCustomerCreditsParams

	return saveBill, updateCustomerCreditsParamsArray, nil
}
