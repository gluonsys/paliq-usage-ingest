package analytics_api

import (
	"encoding/json"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"sort"
	"strings"
	"time"

	"github.com/Rhymond/go-money"
	log "github.com/sirupsen/logrus"
)

func (ah *AnalyticsHandler) getUsagePatterns(writer http.ResponseWriter, request *http.Request) {
	log.Infof("Entering getUsagePatterns")
	consumptionCustomerCosts, pagination := ah.getMonthlyConsumption(writer, request, true, getUsagePatterns)
	usagePatternsResponse := entities.UsagePatternsResponse{}
	for _, consumptionCustomerCost := range consumptionCustomerCosts {
		log.Infof("getUsagePatterns:consumptionCustomerCost\n%v", consumptionCustomerCost.CustomerName)
		for _, consumptionDatedCost := range consumptionCustomerCost.ConsumptionCustomerDatedCosts {
			for _, perPlanCost := range consumptionDatedCost.CustomerPerPlanCosts {
				log.Infof("getUsagePatterns:perPlanCost %s , %s", perPlanCost.PlanID, perPlanCost.PlanName)
				for _, serviceCost := range perPlanCost.ServicePerPlanCosts {
					log.Infof("getUsagePatterns:serviceCost %f , %d", serviceCost.Charges, serviceCost.ChargesCents)
				}
			}
		}
		for _, datedCost := range consumptionCustomerCost.ConsumptionCustomerDatedCosts {
			datedUsagePattern := getDatedUsagePattern(datedCost.FromDate, datedCost.ToDate, usagePatternsResponse)
			if datedUsagePattern == nil {
				datedUsagePattern = &entities.DatedUsagePatterns{
					FromDate: datedCost.FromDate,
					ToDate:   datedCost.ToDate,
				}
				usagePatternsResponse.DatedUsagePatterns = append(usagePatternsResponse.DatedUsagePatterns, datedUsagePattern)
			}
			for _, planCost := range datedCost.CustomerPerPlanCosts {
				for _, serviceCost := range planCost.ServicePerPlanCosts {
					datedUsagePattern.TotalCharges = datedUsagePattern.TotalCharges + serviceCost.Charges
					datedUsagePattern.CurrencyCode = planCost.CurrencyCode
					datedUsagePattern.CurrencySymbol = money.GetCurrency(strings.ToUpper(planCost.CurrencyCode)).Grapheme
					serviceUsagePattern := getServiceUsagePattern(serviceCost.ServiceUID, *datedUsagePattern)
					if serviceUsagePattern == nil {
						serviceUsagePattern = &entities.ServiceUsagePattern{
							ServiceUID:  serviceCost.ServiceUID,
							ServiceName: serviceCost.ServiceName,
						}
						datedUsagePattern.ServiceUsagePatterns = append(datedUsagePattern.ServiceUsagePatterns, serviceUsagePattern)
						log.Infof("getUsagePatterns:consumptionCustomerCost\n%v, \n %v", consumptionCustomerCost.CustomerName, serviceUsagePattern.ServiceName)
					}

					serviceUsagePattern.Charges = serviceUsagePattern.Charges + serviceCost.Charges
					serviceUsagePattern.CurrencyCode = planCost.CurrencyCode
					serviceUsagePattern.CurrencySymbol = planCost.CurrencySymbol
					meterToUsageCost := make(map[string]*entities.MeterPerPlanCost)
					for _, meterCost := range serviceCost.MeterCosts {
						log.Infof("getUsagePatterns:consumptionCustomerCost\n%v, \n %v %v", consumptionCustomerCost.CustomerName, meterCost.MeterName, meterCost.Charges)
						meterPerPlanCost, found := meterToUsageCost[meterCost.MeterName]
						if !found {
							meterPerPlanCost = &entities.MeterPerPlanCost{MeterName: meterCost.MeterName}
							meterToUsageCost[meterCost.MeterName] = meterPerPlanCost
						}
						meterPerPlanCost.MeterUsage = meterPerPlanCost.MeterUsage + meterCost.MeterUsage
						meterPerPlanCost.Charges = meterPerPlanCost.Charges + meterCost.Charges
					}
					for _, meterUsageCost := range meterToUsageCost {
						serviceUsagePattern.MeterPerPlanCosts = append(serviceUsagePattern.MeterPerPlanCosts, *meterUsageCost)
					}
				}
			}
		}
	}
	sort.Slice(usagePatternsResponse.DatedUsagePatterns, func(i, j int) bool {
		return usagePatternsResponse.DatedUsagePatterns[i].FromDate.Before(usagePatternsResponse.DatedUsagePatterns[j].FromDate)
	})
	bs, _ := json.Marshal(usagePatternsResponse)
	log.Info("usagePatternsResponse %s", string(bs))

	apiResponse := entities.ApiResponse{Pagination: pagination}
	apiResponse.Result = usagePatternsResponse
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err := enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
	log.Infof("Exiting getUsagePatterns")
}

func getDatedUsagePattern(from time.Time, to time.Time, response entities.UsagePatternsResponse) *entities.DatedUsagePatterns {
	for _, datedUsagePattern := range response.DatedUsagePatterns {
		if from.Equal(datedUsagePattern.FromDate) && to.Equal(datedUsagePattern.ToDate) {
			return datedUsagePattern
		}
	}
	return nil
}

func getServiceUsagePattern(serviceUID string, datedUsagePattern entities.DatedUsagePatterns) *entities.ServiceUsagePattern {
	for _, serviceUsagePattern := range datedUsagePattern.ServiceUsagePatterns {
		if serviceUsagePattern.ServiceUID == serviceUID {
			return serviceUsagePattern
		}
	}
	return nil
}
