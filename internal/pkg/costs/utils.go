package costs

import (
	"context"
	"encoding/json"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"strings"

	log "github.com/sirupsen/logrus"
)

type CustomerActivePricingPlansAndMetricToServiceMap struct {
	CustomerName               string
	PricingPlans               []entities.PricingPlan
	MetricsToServiceIDs        map[string]string
	MetricToPlanToMeterPricing map[string]map[string]entities.MeterPricing
}

func GetCompanyActivePricingPlansAndMetricToServiceMap(ctx context.Context, db *dal.Queries, companyID int64) (map[string]CustomerActivePricingPlansAndMetricToServiceMap, error) {
	customerToActivePricingPlansAndMetricToServiceMap := make(map[string]CustomerActivePricingPlansAndMetricToServiceMap)
	pricingPlansDB, err := db.GetCompanyPricingPlans(ctx, companyID)
	if err != nil {
		return nil, err
	}
	customersPricingPlans := buildCustomerPricingPlans(pricingPlansDB)
	for externalCustomerID, customerPricingPlans := range customersPricingPlans {
		pricingPlans, metricsToServiceIds, metricToPlanToMeterPricing, accountName, err := getCustomerActivePricingPlansAndMetricToServiceMap(companyID, customerPricingPlans)
		if err != nil {
			return nil, err
		}
		customerToActivePricingPlansAndMetricToServiceMap[externalCustomerID] = CustomerActivePricingPlansAndMetricToServiceMap{
			PricingPlans:               pricingPlans,
			MetricsToServiceIDs:        metricsToServiceIds,
			MetricToPlanToMeterPricing: metricToPlanToMeterPricing,
			CustomerName:               accountName,
		}
	}
	return customerToActivePricingPlansAndMetricToServiceMap, nil
}

func buildCustomerPricingPlans(pricingPlansDB []dal.GetCompanyPricingPlansRow) map[string][]dal.GetCompanyPricingPlansRow {
	customerToPlanMap := make(map[string][]dal.GetCompanyPricingPlansRow)
	for _, pricingPlanDB := range pricingPlansDB {
		externalCustomerID := pricingPlanDB.ExternalGuid
		_, found := customerToPlanMap[externalCustomerID.String]
		if !found {
			customerToPlanMap[externalCustomerID.String] = []dal.GetCompanyPricingPlansRow{}
		}
		customerToPlanMap[externalCustomerID.String] = append(customerToPlanMap[externalCustomerID.String], pricingPlanDB)
	}
	return customerToPlanMap
}

func getCustomerActivePricingPlansAndMetricToServiceMap(companyID int64, pricingPlansDB []dal.GetCompanyPricingPlansRow) ([]entities.PricingPlan, map[string]string, map[string]map[string]entities.MeterPricing, string, error) {
	var pricingPlans []entities.PricingPlan
	metricsToServiceIds := make(map[string]string)
	metricToPlanToMeterPricing := make(map[string]map[string]entities.MeterPricing)
	accountName := ""
	log.Infof("Number of plans in DB:%d", len(pricingPlansDB))
PricingPlanLoop:
	for _, pricingPlanDB := range pricingPlansDB {
		if pricingPlanDB.Status != "active" {
			continue PricingPlanLoop
		}
		var plansPricing []entities.PlanPricing
		if err := json.Unmarshal(pricingPlanDB.PlanJson.Bytes, &plansPricing); err != nil {
			log.Errorf(" couldn't unmarshal a plan for companyID:%d,  %v", companyID, err)
			return pricingPlans, metricsToServiceIds, metricToPlanToMeterPricing, "", err
		}
		for _, servicePricing := range plansPricing {
			log.Infof("servicePricing:%v", servicePricing)
			for _, meterPricing := range servicePricing.MetersPricing {
				if (strings.TrimSpace(meterPricing.MetricKey) == "" && strings.TrimSpace(meterPricing.Pricing.Type) != "fixed") ||
					strings.TrimSpace(meterPricing.Pricing.Type) == "" {
					log.Infof("Ignoring plan: %s", pricingPlanDB.Uid.UUID.String())
					continue PricingPlanLoop // Even if one metric is not setup properly.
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
		//TODO Most likely there can be a non active pricing plan that applies to usage
		// around certain dates. So instead of Status, we should go by the dates of usages,
		// and the pricing plan that was active for that service for that usage time.
		log.Infof("Adding plan: %s with Currency %s", pricingPlanDB.Uid.UUID.String(), pricingPlanDB.Currency)
		pricingPlans = append(pricingPlans, entities.PricingPlan{
			PlanID:       pricingPlanDB.Uid.UUID.String(),
			CurrencyCode: pricingPlanDB.Currency,
			Status:       pricingPlanDB.Status,
			PlanName:     pricingPlanDB.Name,
		})
		accountName = pricingPlanDB.AccountName
	}
	return pricingPlans, metricsToServiceIds, metricToPlanToMeterPricing, accountName, nil
}
