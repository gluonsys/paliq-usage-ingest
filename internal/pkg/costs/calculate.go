package costs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Rhymond/go-money"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"math"
	"math/big"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/paliq_errors"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

// CalculateUsageCosts Get the cost based on usage, applying the pricing plan for this service metric. Uses the startAt and endAt to prorate if need be.
// This is only meant for the Usage apis, and doesn't use the salestax.
func CalculateUsageCosts(ctx context.Context, db *dal.Queries, pgx *pgx.Conn, companyID int64, externalCustomerID string, serviceUID, meterKey string, usage float64, customerToPlans map[string]map[string]dal.GetCustomerActivePricingPlansRow) (money.Money, money.Money, dal.GetCustomerActivePricingPlansRow, float64, []entities.GroupedAllowance, error) {
	customerPlans, found := customerToPlans[externalCustomerID]

	if !found {
		log.Infof(" No active pricing plan found for companyID: %d  customer id:%s", companyID, externalCustomerID)
		return money.Money{}, money.Money{},
			dal.GetCustomerActivePricingPlansRow{}, 0, nil, errors.New(paliq_errors.ErrBillNoPlanConfigured)
	}

	servicePlan, found := customerPlans[serviceUID]
	if !found {
		log.Infof(" No active pricing plan found for companyID: %d  customer id:%s serviceUUID: %s", companyID, externalCustomerID, serviceUID)
		return money.Money{}, money.Money{},
			dal.GetCustomerActivePricingPlansRow{}, 0, nil, errors.New(paliq_errors.ErrBillNoPlanConfiguredForService)
	}
	var planDiscountPercentage float64
	servicePlan.DiscountPercent.AssignTo(&planDiscountPercentage)
	planDiscountPercentageBigFloat := utils.GetDiscountFactor(planDiscountPercentage)
	var plansPricing []entities.PlanPricing
	log.Infof("planDiscountPercentage: %f", planDiscountPercentage)
	if err := json.Unmarshal(servicePlan.PlanJson.Bytes, &plansPricing); err != nil {
		log.Errorf(" couldn't find a plan for companyID:%d,  externalCustomerID: %s, serviceUID: %s", companyID, externalCustomerID, serviceUID)
		return money.Money{}, money.Money{}, dal.GetCustomerActivePricingPlansRow{}, 0, nil, err
	}

	for _, planPricing := range plansPricing {
		if planPricing.ServiceUID.String() == serviceUID {
			for _, meterPricing := range planPricing.MetersPricing {
				if meterPricing.MetricKey == meterKey && meterPricing.Pricing.Details != nil {
					preDiscount, effective, _, totalAllowance, groupedAllowances, err := CalculatePerPlan(ctx, db, pgx, companyID, externalCustomerID, usage, meterPricing, planDiscountPercentageBigFloat, servicePlan.BillingCurrency)
					return preDiscount, effective, servicePlan, totalAllowance, groupedAllowances, err
				}
			}
		}
	}
	return money.Money{}, money.Money{},
		dal.GetCustomerActivePricingPlansRow{}, 0, nil, errors.New(paliq_errors.ErrBillNoPlanConfiguredForMeter)
}

func CalculatePerPlan(ctx context.Context, db *dal.Queries, pgx *pgx.Conn, companyID int64, externalCustomerID string, usage float64, meterPricing entities.MeterPricing,
	discountPercent *big.Float, currencyCode string) (money.Money, money.Money, *entities.UsageCostBreakup, float64, []entities.GroupedAllowance, error) {
	switch meterPricing.Pricing.Type {
	case utils.PricingTypeUsage:
		return calculatePayAsYouGoCost(ctx, db, pgx, companyID, externalCustomerID, usage, meterPricing, discountPercent, currencyCode)
	case utils.PricingTypeFixed:
		return calculateFixedCost(ctx, db, pgx, companyID, usage, meterPricing, discountPercent, currencyCode)
	case utils.PricingTypeVolume:
		return calculateVolumeCost(ctx, db, pgx, companyID, externalCustomerID, usage, meterPricing, discountPercent, currencyCode)
	case utils.PricingTypeTiered:
		fallthrough
	case utils.PricingTypeTieredAlt:
		return calculateTieredCost(ctx, db, pgx, companyID, externalCustomerID, usage, meterPricing, discountPercent, currencyCode)
	default:
		log.Errorf(" Unsupported plan type :%s", meterPricing.Pricing.Type)
		return *money.New(0, currencyCode), *money.New(0, currencyCode), nil, 0, nil, errors.New(paliq_errors.ErrPricingTypeNotSupported)
	}
}

func calculatePayAsYouGoCost(ctx context.Context, db *dal.Queries, pgx *pgx.Conn, companyID int64, externalCustomerID string, usage float64, meterPricing entities.MeterPricing,
	planDiscountPercent *big.Float, currencyCode string) (money.Money, money.Money, *entities.UsageCostBreakup, float64, []entities.GroupedAllowance, error) {
	usageObj, err := entities.GetPricingDetailUsageObj(meterPricing)
	allowanceSum, allowances := getGroupedAllowances(ctx, pgx, companyID, externalCustomerID, usageObj.Allowance)
	if err != nil {
		log.Errorf(" could not add effectiveCost to usage %v", err)
		return *money.New(0, currencyCode), *money.New(0, currencyCode), nil, 0, nil, err
	}
	usage = usage - allowanceSum
	meterFactor, priceFactor := getUnitOfMeasureFactor(ctx, db, companyID, meterPricing.MetricKey, usageObj.Uom)
	usageCost := big.NewFloat(usage * (usageObj.UnitPrice / float64(usageObj.PricingUnit)))
	log.Infof("OriginalUsageCost: %v meterKey: %s  usage: %f", usageCost, meterPricing.MetricKey, usage)
	usageCost.Mul(usageCost, meterFactor)
	usageCost.Quo(usageCost, priceFactor)
	log.Infof("ModifiedusageCost: %v , meterKey: %s, usage: %f", usageCost, meterPricing.MetricKey, usage)
	usageCostValue, _ := usageCost.Float64()
	unitPriceDiscountPercent := utils.GetDiscountFactor(usageObj.DiscountPercent) // 10% is converted to 0.1 here.
	preDiscount, effective, err := calculateCosts(usageCostValue, unitPriceDiscountPercent, planDiscountPercent, currencyCode)
	return preDiscount, effective, nil, allowanceSum, allowances, err
}

func calculateVolumeCost(ctx context.Context, db *dal.Queries, pgx *pgx.Conn, companyID int64, externalCustomerID string, usage float64, meterPricing entities.MeterPricing,
	discountPercent *big.Float, currencyCode string) (money.Money, money.Money, *entities.UsageCostBreakup, float64, []entities.GroupedAllowance, error) {
	volumesObj, err := entities.GetPricingDetailVolumesObj(meterPricing)
	allowanceSum, allowances := getGroupedAllowances(ctx, pgx, companyID, externalCustomerID, volumesObj.Allowance)
	usage = usage - allowanceSum
	meterFactor, priceFactor := getUnitOfMeasureFactor(ctx, db, companyID, meterPricing.MetricKey, volumesObj.Uom)
	if err != nil {
		log.Errorf(" could not add effectiveCost to usage %v", err)
		return *money.New(0, currencyCode), *money.New(0, currencyCode), nil, allowanceSum, allowances, err
	}
	for _, tier := range volumesObj.Levels {
		if tier.Start <= usage && usage <= tier.End {
			usageCost := big.NewFloat(usage * (tier.UnitPrice / tier.NumUnits))
			log.Infof("OriginalusageCost: %v,  meterKry: %s, usage : %f", usageCost, meterPricing.MetricKey, usage)
			usageCost.Mul(usageCost, meterFactor)
			usageCost.Quo(usageCost, priceFactor)
			log.Infof("ModifiedusageCost: %v, meterKey : %s, usage: %f", usageCost, meterPricing.MetricKey, usage)
			usageCostValue, _ := usageCost.Float64()
			unitPriceDiscountPercent := utils.GetDiscountFactor(tier.DiscountPercent) // 10% is converted to 0.1 here.
			preDiscount, effective, err := calculateCosts(usageCostValue, unitPriceDiscountPercent, discountPercent, currencyCode)
			return preDiscount, effective, nil, 0, nil, err
		}
	}
	return *money.New(0, currencyCode), *money.New(0, currencyCode), nil, 0, nil, errors.New(paliq_errors.ErrPricingTypeVolumeMisconfigured)
}
func calculateFixedCost(ctx context.Context, db *dal.Queries, pgx *pgx.Conn, companyID int64, usage float64, meterPricing entities.MeterPricing,
	discountPercent *big.Float, currencyCode string) (money.Money, money.Money, *entities.UsageCostBreakup, float64, []entities.GroupedAllowance, error) {
	fixedObj, err := entities.GetPricingDetailFixedObj(meterPricing)
	if err != nil {
		log.Errorf(" could not add effectiveCost to usage %v", err)
		return *money.New(0, currencyCode), *money.New(0, currencyCode), nil, 0, nil, err
	}
	usageCost := fixedObj.BasePrice
	unitPriceDiscountPercent := utils.GetDiscountFactor(fixedObj.DiscountPercent) // 10% is converted to 0.1 here.
	preDiscount, effective, err := calculateCosts(usageCost, unitPriceDiscountPercent, discountPercent, currencyCode)
	return preDiscount, effective, nil, 0, nil, err
}

func calculateTieredCost(ctx context.Context, db *dal.Queries, pgx *pgx.Conn, companyID int64, externalCustomerID string, usage float64, meterPricing entities.MeterPricing,
	discountPercent *big.Float, currencyCode string) (money.Money, money.Money, *entities.UsageCostBreakup, float64, []entities.GroupedAllowance, error) {
	tiersObj, err := entities.GetPricingDetailTiersObj(meterPricing)
	allowanceSum, allowances := getGroupedAllowances(ctx, pgx, companyID, externalCustomerID, tiersObj.Allowance)
	usageCost := 0.0
	postUnitPriceDiscountUsageCost := 0.0
	usageLeft := usage - allowanceSum
	usageCostBreakup := &entities.UsageCostBreakup{PricingType: utils.PricingTypeTieredAlt}
	meterFactor, priceFactor := getUnitOfMeasureFactor(ctx, db, companyID, meterPricing.MetricKey, tiersObj.Uom)

	if err != nil {
		log.Errorf(" could not add effectiveCost to usage %v", err)
		return *money.New(0, currencyCode), *money.New(0, currencyCode), nil, 0, nil, err
	}
	log.Infof("tiersObj: %v size:%d", tiersObj, len(tiersObj.Levels))
	lastTierEnd := 0.0
	for _, tier := range tiersObj.Levels {
		lastTierEnd = tier.End
		tierConsumed := 0.0
		tierRange := tier.End - tier.Start + 1
		if usageLeft < tierRange {
			tierConsumed = usageLeft
		} else {
			tierConsumed = tierRange
		}
		usageLeft = usageLeft - tierConsumed
		tierCost := big.NewFloat(tierConsumed * (tier.UnitPrice / tier.NumUnits))
		log.Infof("OriginalusageCost: %v,  meterKey: %s, usage: %f", tierCost, meterPricing.MetricKey, tierConsumed)
		tierCost.Mul(tierCost, meterFactor)
		tierCost.Quo(tierCost, priceFactor)
		log.Infof("ModifiedusageCost: %v , meterKey : %s, usage: %f", tierCost, meterPricing.MetricKey, tierConsumed)
		tierCostValue, _ := tierCost.Float64()
		usageCost = usageCost + tierCostValue
		unitPriceDiscountPercent := utils.GetDiscountFactor(tier.DiscountPercent) // 10% is converted to 0.1 here.
		preDiscountTier, effectiveTier, err := calculateCosts(tierCostValue, unitPriceDiscountPercent, discountPercent, currencyCode)
		_, postUnitPriceDiscountUsageCostTier, err := calculateCosts(tierCostValue, unitPriceDiscountPercent, nil, currencyCode)
		postUnitPriceDiscountUsageCost = postUnitPriceDiscountUsageCost + utils.CentsToDollar(postUnitPriceDiscountUsageCostTier.Amount())
		if err != nil {
			return *money.New(0, currencyCode), *money.New(0, currencyCode), nil, 0, nil, err
		}
		usageCostBreakup.UsageCostBreakupElements = append(usageCostBreakup.UsageCostBreakupElements,
			entities.UsageCostBreakupElement{
				Name:         tier.Name,
				Usage:        tierConsumed,
				Cost:         preDiscountTier,
				PostDiscount: effectiveTier,
				//TODO Should remove description from here. It shouldn't be the cost calculating backend that should
				// add it.
				Description: fmt.Sprintf("usage: tier start:%.2f end:%.2f ", tier.Start, tier.End),
			},
		)
		log.Infof("tiers Loop:  tier:%v, usage: %f, usageCost:%f, tierConsumed:%f", tier, usage, usageCost, tierConsumed)
	}

	if usageLeft > 0 {
		log.Infof("usageLeft :%f", usageLeft)
		if meterPricing.Pricing.Overage.NumUnits > 0 {
			overageCost := big.NewFloat(usageLeft * (meterPricing.Pricing.Overage.UnitPrice / meterPricing.Pricing.Overage.NumUnits))
			log.Infof("OriginalusageCost: %v, meterKey %s, overage: %f", overageCost, meterPricing.MetricKey, usageLeft)
			overageCost.Mul(overageCost, meterFactor)
			overageCost.Quo(overageCost, priceFactor)
			log.Infof("ModifiedusageCost: %v, meterKey: %s, usage: %f", overageCost, meterPricing.MetricKey, usageLeft)
			overageCostValue, _ := overageCost.Float64()
			usageCost = usageCost + overageCostValue
			unitPriceDiscountPercent := utils.GetDiscountFactor(meterPricing.Pricing.Overage.DiscountPercent) // 10% is converted to 0.1 here.
			preDiscountTier, effectiveTier, err := calculateCosts(overageCostValue, unitPriceDiscountPercent, discountPercent, currencyCode)
			_, postUnitPriceDiscountUsageCostTier, err := calculateCosts(overageCostValue, unitPriceDiscountPercent, nil, currencyCode)
			postUnitPriceDiscountUsageCost = postUnitPriceDiscountUsageCost + utils.CentsToDollar(postUnitPriceDiscountUsageCostTier.Amount())
			if err != nil {
				return *money.New(0, currencyCode), *money.New(0, currencyCode), nil, 0, nil, err
			}
			usageCostBreakup.UsageCostBreakupElements = append(usageCostBreakup.UsageCostBreakupElements,
				entities.UsageCostBreakupElement{
					Name:         "Overage",
					Usage:        usageLeft,
					Cost:         preDiscountTier,
					PostDiscount: effectiveTier,
					Description:  fmt.Sprintf("usage: > %.2f overage, spill over beyond the last tier.", lastTierEnd),
				},
			)
		}
	}
	preDiscount, effective, err := calculateCosts(postUnitPriceDiscountUsageCost, nil, discountPercent, currencyCode)
	return preDiscount, effective, usageCostBreakup, allowanceSum, allowances, err
}

func calculateCosts(usageCostIn float64, unitPriceDiscountPercent *big.Float, planDiscountPercent *big.Float, currencyCode string) (money.Money, money.Money, error) {
	usageCost := math.Round(usageCostIn*100) / 100
	log.Infof("usageCostIn:%f  UsageCost: %f", usageCostIn, usageCost)
	preDiscountCostBigFloat := big.NewFloat(usageCost)                          // Convert Dollar usageCost float64 to Dollar BigFloat
	preDiscountCostBigFloat.Mul(preDiscountCostBigFloat, utils.HundredBigFloat) // Convert Dollars to Cents
	effectiveCost := big.NewFloat(1.00)
	// Initialize Effective Cost big Float
	if planDiscountPercent != nil {
		log.Infof("DiscountPercent: %s", planDiscountPercent.String())
		effectiveCost.Sub(effectiveCost, planDiscountPercent) // Subtract from 1.00 to get actual effective factor
	}
	if unitPriceDiscountPercent != nil {
		unitPriceDiscountCostFactor := big.NewFloat(1.00)
		unitPriceDiscountCostFactor.Sub(unitPriceDiscountCostFactor, unitPriceDiscountPercent)
		log.Infof("unitPriceDiscountPercent: %s", unitPriceDiscountPercent.String())
		effectiveCost.Mul(effectiveCost, unitPriceDiscountCostFactor) // multiply with effective cost (factor) - so 10% unit price discount, and 10% plan discount
		// will make effectiveCost (as a factor) here to be equal to 0.81.
	}
	log.Infof("EffectiveCostFactor: %f", effectiveCost)
	effectiveCost.Mul(effectiveCost, preDiscountCostBigFloat) // Multiply with pre discount cents to get actual cents
	preDiscountCents, accuracy := preDiscountCostBigFloat.Int64()
	log.Infof("calculateCosts:preDiscountCents %d, accuracy: %s ", preDiscountCents, accuracy.String()) // fractional cents rounded down
	effectiveCents, accuracy := effectiveCost.Int64()
	log.Infof("calculateCosts:effectiveCents %d accuracy: %s ", effectiveCents, accuracy.String()) // fractional cents rounded down
	return *money.New(preDiscountCents, currencyCode), *money.New(effectiveCents, currencyCode), nil
}

func IsUsageBillable(usageTime time.Time, meterKey string, servicePlansMap map[string]map[string]dal.GetCustomerActivePricingPlansRow) bool {
	return true
}

func getGroupedAllowances(ctx context.Context, pgx *pgx.Conn, companyID int64, externalCustomerID string, queryIn string) (float64, []entities.GroupedAllowance) {
	var allowances []entities.GroupedAllowance
	allowanceSum := 0.0
	if strings.TrimSpace(queryIn) != "" {
		query := buildAllowanceQuery(queryIn)
		query = fmt.Sprintf(query, companyID, externalCustomerID)
		log.Infof("AllowanceQueryFormed: %s", query)
		rows, err := pgx.Query(ctx, query)
		if err != nil {
			log.Errorf("while running query for allowances for company %d, query: %s, %v", companyID, query, err)
			return 0.0, nil
		}
		for rows.Next() {
			var allowance float64
			var group string
			err := rows.Scan(&allowance, &group)
			if err != nil {
				log.Errorf("while scanning result set for allowances for company %d, query: %s, %v", companyID, query, err)
				return 0.0, nil
			}
			allowances = append(allowances, entities.GroupedAllowance{Value: allowance, Group: group})
			allowanceSum += allowance
		}
	} else {
		log.Infof("Allowances: No allowances query present")
		return 0.0, nil
	}
	log.Infof("Allowances: %f, all: %v", allowanceSum, allowances)
	return allowanceSum, allowances
}

func buildAllowanceQuery(query string) string {
	tokens := strings.Split(query, "where")
	if len(tokens) < 2 {
		return "select 0.0::double precision"
	}
	var queryBuilder strings.Builder
	queryBuilder.WriteString("select (")
	selected := strings.Split(tokens[0], ",")
	queryBuilder.WriteString(strings.TrimSpace(selected[0]))
	queryBuilder.WriteString(")::double precision")
	if len(selected) > 1 {
		for _, grpBy := range selected[1:] {
			queryBuilder.WriteString(",")
			queryBuilder.WriteString(grpBy)
		}
	}
	queryBuilder.WriteString(" from usages where company_id=%d and external_customer_id='%s' and ")
	queryBuilder.WriteString(strings.TrimSpace(tokens[1]))
	return queryBuilder.String()
}

func getUnitOfMeasureFactor(ctx context.Context, db *dal.Queries, companyID int64, meterKey, pricingUoMID string) (*big.Float, *big.Float) {
	pricingUoMUUID, err := uuid.Parse(pricingUoMID)
	if err != nil {
		log.Errorf("Pricing UoM UUID not proper for company %d, meter: %s, uomID : %s", companyID, meterKey, pricingUoMID)
		return big.NewFloat(1.0), big.NewFloat(1.0)
	}
	units, err := db.GetMetricAndPricingUnitOfMeasurements(ctx,
		dal.GetMetricAndPricingUnitOfMeasurementsParams{
			CompanyID: companyID,
			MeterKey:  meterKey,
			Column3:   pricingUoMUUID,
		},
	)
	meterRatio, meterRatioFound := int64(1), false
	priceRatio, priceRatioFound := int64(1), false

	if err != nil {
		log.Errorf(" Error while getting the units of measurement factor while calculating cost , %d, %s, %s, %v", companyID, meterKey, pricingUoMID, err)
		return big.NewFloat(1.0), big.NewFloat(1.0)
	}
	for _, unit := range units {
		if unit.UomFor == "meter" {
			meterRatio = unit.Ratio
			meterRatioFound = true
		} else if unit.UomFor == "price" {
			priceRatio = unit.Ratio
			priceRatioFound = true
		}
	}

	if !(priceRatioFound && meterRatioFound) {
		log.Errorf(" Unit of measurements data not properly setup, %d, %s, %s", companyID, meterKey, pricingUoMID)
		return big.NewFloat(1.0), big.NewFloat(1.0)
	}

	meterFactor := big.NewFloat(float64(meterRatio))
	priceFactor := big.NewFloat(float64(priceRatio))
	log.Infof("getUnitOfMeasureFactor : company: %d, meter: %s , pricingUomID:%s,  meterRatio: %d, pricingRatio: %d meterFactor : %v  priceFactor: %v", companyID, meterKey, pricingUoMID, meterRatio, priceRatio, meterFactor, priceFactor)
	return meterFactor, priceFactor
}
