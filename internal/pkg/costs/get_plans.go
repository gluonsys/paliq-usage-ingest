package costs

import (
	"context"
	"encoding/json"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"strings"
)

// GetExternalCustomerIDToPricingPlanMaps TODO return the default service plans in a separate map as well. Those will be used when we
// dont find a customer's pricing plan for a service in this map.
func GetExternalCustomerIDToPricingPlanMaps(ctx context.Context, db *dal.Queries, companyID int64) (map[string]map[string]dal.GetCustomerActivePricingPlansRow, map[string]string, error) {
	rows, err := db.GetCustomerActivePricingPlans(ctx, companyID)
	log.Infof("GetCustomerActivePricingPlans : lenghth is %d", len(rows))
	if err != nil {
		log.Errorf(" getExternalCustomerIDToPricingPlanMap: Couldn't get active pricing plans for company:%d", companyID)
		return nil, nil, err
	}
	log.Infof("getExternalCustomerIDToPricingPlanMap: companyID:%d,  len(rows):%d", companyID, len(rows))
	customerIDToPlanMap := make(map[string]map[string]dal.GetCustomerActivePricingPlansRow)
	meterKeyToServiceMap := make(map[string]string)
	for _, row := range rows {
		serviceToRow := func(row dal.GetCustomerActivePricingPlansRow) map[string]dal.GetCustomerActivePricingPlansRow {
			serviceToRowMap := make(map[string]dal.GetCustomerActivePricingPlansRow)
			var plansPricing []entities.PlanPricing
			if err := json.Unmarshal(row.PlanJson.Bytes, &plansPricing); err != nil {
				log.Errorf(" couldn't find a plan for companyID:%d,  externalCustomerID: %v", companyID, row.ExternalGuid)
				return serviceToRowMap
			}
			for _, planPricing := range plansPricing {
				serviceToRowMap[planPricing.ServiceUID.String()] = row
				for _, meterPricing := range planPricing.MetersPricing {
					log.Infof("GetCustomerActivePricingPlansRow: key:%s, service:%s", meterPricing.MetricKey, planPricing.ServiceUID.String())
					if strings.TrimSpace(meterPricing.MetricKey) != "" {
						meterKeyToServiceMap[strings.TrimSpace(meterPricing.MetricKey)] = planPricing.ServiceUID.String()
					}
				}
			}
			return serviceToRowMap
		}(row)
		serviceMetricToPlanMap, exists := customerIDToPlanMap[row.ExternalGuid.String]
		if exists {
			for k, v := range serviceToRow {
				serviceMetricToPlanMap[k] = v
			}
		} else {
			customerIDToPlanMap[row.ExternalGuid.String] = serviceToRow
		}
	}

	return customerIDToPlanMap, meterKeyToServiceMap, nil
}

// GetExternalCustomerIDToDatedPricingPlanMaps TODO return the default service plans in a separate map as well. Those will be used when we
// dont find a customer's pricing plan for a service in this map.
func GetExternalCustomerIDToDatedPricingPlanMaps(ctx context.Context, db *dal.Queries, companyID int64) (map[string]map[string]dal.GetCustomerActivePricingPlansRow, map[string]string, error) {
	rows, err := db.GetCustomerActivePricingPlans(ctx, companyID)
	log.Infof("GetCustomerActivePricingPlans : lenghth is %d", len(rows))
	if err != nil {
		log.Errorf(" getExternalCustomerIDToPricingPlanMap: Couldn't get active pricing plans for company:%d", companyID)
		return nil, nil, err
	}
	log.Infof("getExternalCustomerIDToPricingPlanMap: companyID:%d,  len(rows):%d", companyID, len(rows))
	customerIDToPlanMap := make(map[string]map[string]dal.GetCustomerActivePricingPlansRow)
	meterKeyToServiceMap := make(map[string]string)
	for _, row := range rows {
		serviceToRow := func(row dal.GetCustomerActivePricingPlansRow) map[string]dal.GetCustomerActivePricingPlansRow {
			serviceToRowMap := make(map[string]dal.GetCustomerActivePricingPlansRow)
			var plansPricing []entities.PlanPricing
			if err := json.Unmarshal(row.PlanJson.Bytes, &plansPricing); err != nil {
				log.Errorf(" couldn't find a plan for companyID:%d,  externalCustomerID: %v", companyID, row.ExternalGuid)
				return serviceToRowMap
			}
			for _, planPricing := range plansPricing {
				serviceToRowMap[planPricing.ServiceUID.String()] = row
				for _, meterPricing := range planPricing.MetersPricing {
					log.Infof("GetCustomerActivePricingPlansRow: key:%s, service:%s", meterPricing.MetricKey, planPricing.ServiceUID.String())
					if strings.TrimSpace(meterPricing.MetricKey) != "" {
						meterKeyToServiceMap[strings.TrimSpace(meterPricing.MetricKey)] = planPricing.ServiceUID.String()
					}
				}
			}
			return serviceToRowMap
		}(row)
		serviceMetricToPlanMap, exists := customerIDToPlanMap[row.ExternalGuid.String]
		if exists {
			for k, v := range serviceToRow {
				serviceMetricToPlanMap[k] = v
			}
		} else {
			customerIDToPlanMap[row.ExternalGuid.String] = serviceToRow
		}
	}

	return customerIDToPlanMap, meterKeyToServiceMap, nil
}
