package billing_api

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Rhymond/go-money"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/costs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

type CustomersUsageGroupedByMeter struct {
	CompanyID  int64   `json:"company_id"`
	MeterGroup string  `json:"meter_group"`
	MeterKey   string  `json:"meter_key"`
	UsageValue float64 `json:"usage_value"`
}

func (bh *BillingHandler) showCustomersAndPlansComparisons(writer http.ResponseWriter, request *http.Request) {
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" showCustomersAndPlansComparisons: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	comparisonsRequest := entities.CustomersPlanComparisonsRequest{}
	d := json.NewDecoder(request.Body)
	//d.DisallowUnknownFields()
	if err := d.Decode(&comparisonsRequest); err != nil {
		log.Errorf("Incorrect comparisons request %s", err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	if comparisonsRequest.ServiceID == nil || len(comparisonsRequest.PlanIds) == 0 {
		log.Error("Incorrect comparisons request: Service ID and PlandIDs are mandatory")
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	if comparisonsRequest.From == nil || comparisonsRequest.To == nil {
		now := time.Now()
		sizMonthsBack := utils.RoundDownToMonthStart(now, 7, utils.DefaultTimeZone)
		comparisonsRequest.From = &sizMonthsBack
		thisMonthStart := utils.RoundDownToMonthStart(now, 1, utils.DefaultTimeZone)
		comparisonsRequest.To = &thisMonthStart
	}

	pricingPlans, metricsToServiceIDMap, metricToPlanToMeterPricing, err := bh.getCompanyPricingPlansAndMetricToServiceMap(request.Context(), companyID, comparisonsRequest.PlanIds)
	getPricing := func(meter, planID string) (entities.MeterPricing, error) {
		planToPricingMap, found := metricToPlanToMeterPricing[meter]
		if !found {
			return entities.MeterPricing{}, errors.New("plan Pricing Not found")
		}
		pricing, found := planToPricingMap[planID]
		if !found {
			return entities.MeterPricing{}, errors.New("plan Pricing Not found")
		}
		return pricing, nil
	}
	if err != nil {
		log.Errorf("getCompanyPricingPlansAndMetricToServiceMap %v ", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	comparisonResponse := &entities.CustomersPlanComparisonsResponse{}

	var comparisons []*entities.CustomersPlansComparisons

	customerUsages, err := bh.getCustomerUsages(
		request.Context(),
		companyID,
		comparisonsRequest.From,
		comparisonsRequest.To,
		getServiceMeters(*comparisonsRequest.ServiceID, metricsToServiceIDMap),
		comparisonsRequest.ExternalCustomerID,
	)
	if err != nil {
		log.Errorf("getCustomerUsages %v ", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	getPricingPlan := func(pricingPlanID string) *entities.PricingPlan {
		for _, pricingPlan := range pricingPlans {
			if pricingPlan.PlanID == pricingPlanID {
				return &pricingPlan
			}
		}
		return nil
	}
	for _, pricingPlanID := range comparisonsRequest.PlanIds {
		pricingPlan := getPricingPlan(pricingPlanID)
		if pricingPlan == nil {
			log.Errorf("couldn't find the pricing plan corresponding to %s", pricingPlanID)
			continue
		}
		comparison := &entities.CustomersPlansComparisons{
			PlanID:          pricingPlan.PlanID,
			PlanName:        pricingPlan.PlanName,
			CurrencyCode:    pricingPlan.CurrencyCode,
			PlanDescription: pricingPlan.PlanDescription,
			CurrencySymbol:  money.GetCurrency(strings.ToUpper(pricingPlan.CurrencyCode)).Grapheme,
		}
		comparisons = append(comparisons, comparison)
		for _, customerUsage := range customerUsages {
			meter := customerUsage.MeterKey
			pricing, err := getPricing(meter, pricingPlanID)
			if err != nil {
				log.Errorf("couldn't get plan pricing for meter %s, planID: %s , plan:%s %v", meter, pricingPlan.PlanID, pricingPlan.PlanName, err)
				continue
			}
			cost, _, usageCostBreakup, _, groupedAllowance, err := costs.CalculatePerPlan(request.Context(), bh.db, bh.pgxConn, companyID, *comparisonsRequest.ExternalCustomerID, customerUsage.UsageValue, pricing, nil, pricingPlan.CurrencyCode)
			if err != nil {
				log.Errorf("couldn't calculate cost for meter %s, planID: %s , plan:%s %v", meter, pricingPlan.PlanID, pricingPlan.PlanName, err)
				continue
			}
			meterPlanCost := &entities.MeterPerPlanCost{
				PricingType: pricing.Pricing.Type,
				MeterName:   pricing.MetricName,
				MeterUsage:  customerUsage.UsageValue,
				Charges:     utils.CentsToDollar(cost.Amount()),
				CostBreakup: buildMeterPlanCostBreakup(usageCostBreakup),
				Allowances:  groupedAllowance,
			}

			comparison.MeterCosts = append(comparison.MeterCosts, meterPlanCost)
			comparison.Charges = comparison.Charges + utils.CentsToDollar(cost.Amount())
			comparison.ChargesCents = comparison.ChargesCents + cost.Amount()
		}
	}

	comparisonResponse.CustomersPlansComparisons = comparisons

	apiResponse := entities.ApiResponse{}
	apiResponse.Result = comparisonResponse
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
	log.Infof("Exiting showCustomersAndPlansComparisons")
}

func buildMeterPlanCostBreakup(breakup *entities.UsageCostBreakup) []entities.MeterPerPlanCostBreakupElement {
	if breakup == nil {
		return nil
	}
	var rv []entities.MeterPerPlanCostBreakupElement
	for _, breakupElem := range breakup.UsageCostBreakupElements {
		meterPlanCostBreakupElement := entities.MeterPerPlanCostBreakupElement{
			MeterUsage:  breakupElem.Usage,
			Charges:     utils.CentsToDollar(breakupElem.Cost.Amount()),
			Name:        breakupElem.Name,
			Description: breakupElem.Description,
		}
		rv = append(rv, meterPlanCostBreakupElement)
	}
	return rv
}
func getServiceMeters(serviceID string, metricToService map[string]string) []string {
	var meters []string
	for k, v := range metricToService {
		if v == serviceID {
			meters = append(meters, k)
		}
	}
	return meters
}

func (bh *BillingHandler) getCompanyPricingPlansAndMetricToServiceMap(ctx context.Context, companyID int64, planIDs []string) ([]entities.PricingPlan, map[string]string, map[string]map[string]entities.MeterPricing, error) {
	var planUids []uuid.UUID
	for _, s := range planIDs {
		if uid, err := uuid.Parse(s); err == nil {
			planUids = append(planUids, uid)
		}
	}
	log.Infof("Getting plans for [%v], [%v]", planUids, planIDs)

	pricingPlansDB, err := bh.db.GetPricingPlans(ctx, dal.GetPricingPlansParams{
		CompanyID: companyID,
		Column2:   planUids,
	})
	var pricingPlans []entities.PricingPlan
	if err != nil {
		return nil, nil, nil, err
	}
	metricsToServiceIds := make(map[string]string)
	metricToPlanToMeterPricing := make(map[string]map[string]entities.MeterPricing)
	log.Infof("Number of plans in DB:%d", len(pricingPlansDB))
	//PricingPlanLoop:
	for _, pricingPlanDB := range pricingPlansDB {
		var plansPricing []entities.PlanPricing
		if err := json.Unmarshal(pricingPlanDB.PlanJson.Bytes, &plansPricing); err != nil {
			log.Errorf(" couldn't unmarshal a plan for companyID:%d,  %v", companyID, err)
			return pricingPlans, metricsToServiceIds, metricToPlanToMeterPricing, err
		}
		for _, servicePricing := range plansPricing {
			log.Infof("servicePricing:%v", servicePricing)
			for _, meterPricing := range servicePricing.MetersPricing {
				if strings.TrimSpace(meterPricing.MetricKey) == "" ||
					strings.TrimSpace(meterPricing.Pricing.Type) == "" {
					log.Infof("Ignoring plan: %s", pricingPlanDB.Uid.UUID.String())
					// continue PricingPlanLoop // Even if one metric is not setup properly.
					continue // Assume it is base charge
				}
				metersService, found := metricsToServiceIds[meterPricing.MetricKey]
				log.Infof("meterKey: %s serviceUID : %s meterPricing: %v", meterPricing.MetricKey, servicePricing.ServiceUID.String(), meterPricing)
				if found && metersService != servicePricing.ServiceUID.String() {
					log.Errorf(" Same Meter Key bound to different services. This is an error! meter: %s, serviceA:%s  serviceB:%s", meterPricing.MetricKey, metersService, servicePricing.ServiceUID.String())
				} else {
					metricsToServiceIds[meterPricing.MetricKey] = servicePricing.ServiceUID.String()
				}
				plantToMeterPricing, found := metricToPlanToMeterPricing[meterPricing.MetricKey]
				if !found {
					plantToMeterPricing = make(map[string]entities.MeterPricing)
					metricToPlanToMeterPricing[meterPricing.MetricKey] = plantToMeterPricing
				}
				log.Infof("plantToMeterPricing = %s", meterPricing.Pricing.Type)
				plantToMeterPricing[pricingPlanDB.Uid.UUID.String()] = meterPricing
			}
		}
		log.Infof("Adding plan: %s", pricingPlanDB.Uid.UUID.String())
		pricingPlans = append(pricingPlans, entities.PricingPlan{
			PlanID:          pricingPlanDB.Uid.UUID.String(),
			CurrencyCode:    pricingPlanDB.Currency,
			PlanName:        pricingPlanDB.Name,
			PlanDescription: pricingPlanDB.Description.String,
		})

	}
	return pricingPlans, metricsToServiceIds, metricToPlanToMeterPricing, nil
}

func (bh *BillingHandler) getCustomerUsages(ctx context.Context, companyID int64, from, to *time.Time, meters []string, externalCustomerID *string) ([]CustomersUsageGroupedByMeter, error) {
	var usages []CustomersUsageGroupedByMeter
	if externalCustomerID != nil {
		cUsages, err := bh.db.GetCustomerServiceUsageGroupedByMeter(ctx,
			dal.GetCustomerServiceUsageGroupedByMeterParams{
				CompanyID:          companyID,
				StartDate:          *from,
				EndDate:            *to,
				ExternalCustomerID: *externalCustomerID,
				Column5:            meters,
			},
		)
		if err != nil {
			return usages, err
		}
		for _, cUsage := range cUsages {
			usage := CustomersUsageGroupedByMeter{
				CompanyID:  companyID,
				MeterGroup: cUsage.MeterGroup,
				MeterKey:   cUsage.MeterKey,
				UsageValue: cUsage.TotalUsage,
			}
			usages = append(usages, usage)
		}
		return usages, nil
	}

	cUsages, err := bh.db.GetAllCustomerServiceUsageGroupedByMeter(ctx,
		dal.GetAllCustomerServiceUsageGroupedByMeterParams{
			CompanyID: companyID,
			StartDate: *from,
			EndDate:   *to,
			Column4:   meters,
		},
	)
	if err != nil {
		return usages, err
	}
	for _, cUsage := range cUsages {
		usage := CustomersUsageGroupedByMeter{
			CompanyID:  companyID,
			MeterGroup: cUsage.MeterGroup,
			MeterKey:   cUsage.MeterKey,
			UsageValue: cUsage.TotalUsage,
		}
		usages = append(usages, usage)
	}
	return usages, nil

}
