package analytics_api

import (
	"encoding/json"
	"github.com/Rhymond/go-money"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"strings"
)

func (ah *AnalyticsHandler) getTotalConsumption(writer http.ResponseWriter, request *http.Request) {
	log.Infof("Entering getTotalConsumption")
	consumptionCustomerCosts, _ := ah.getMonthlyConsumption(writer, request, false, getTotalConsumption)
	meterToUsageCost := make(map[string]*entities.MeterPerPlanCost)
	totalConsumptionResponse := entities.TotalConsumptionResponse{}
	for _, consumptionCustomerCost := range consumptionCustomerCosts {
		for _, datedCost := range consumptionCustomerCost.ConsumptionCustomerDatedCosts {
			for _, planCost := range datedCost.CustomerPerPlanCosts {
				for _, serviceCost := range planCost.ServicePerPlanCosts {
					totalConsumptionResponse.TotalCharges = totalConsumptionResponse.TotalCharges + serviceCost.Charges
					totalConsumptionResponse.CurrencyCode = planCost.CurrencyCode
					totalConsumptionResponse.CurrencySymbol = money.GetCurrency(strings.ToUpper(planCost.CurrencyCode)).Grapheme
					for _, meterCost := range serviceCost.MeterCosts {
						meterPerPlanCost, found := meterToUsageCost[meterCost.MeterName]
						if !found {
							meterPerPlanCost = &entities.MeterPerPlanCost{MeterName: meterCost.MeterName}
							meterToUsageCost[meterCost.MeterName] = meterPerPlanCost
						}
						meterPerPlanCost.MeterUsage = meterPerPlanCost.MeterUsage + meterCost.MeterUsage
						meterPerPlanCost.Charges = meterPerPlanCost.Charges + meterCost.Charges
					}
				}
			}
		}
	}

	for meterName, meterUsageCost := range meterToUsageCost {
		log.Infof("Meter: %s, cost: %v", meterName, meterUsageCost.Charges)
		totalConsumptionResponse.MeterPerPlanCosts = append(totalConsumptionResponse.MeterPerPlanCosts, *meterUsageCost)
	}
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = totalConsumptionResponse
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err := enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
	log.Infof("Exiting getTotalConsumption")
}
