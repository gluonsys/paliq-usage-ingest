package analytics_api

import (
	"encoding/json"
	"github.com/Rhymond/go-money"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"strings"
)

func (ah *AnalyticsHandler) getMonthlyByCustomer(writer http.ResponseWriter, request *http.Request) {
	log.Infof("Entering getMonthlyByCustomer")
	consumptionCustomerCosts, pagination := ah.getMonthlyConsumption(writer, request, true, getMonthlyConsumptionByCustomer)
	consumptionResponse := entities.ConsumptionByCustomerResponse{}
	b, err := json.Marshal(consumptionCustomerCosts)
	log.Infof("consumptionCustomerCosts: %s", string(b))
	var customerConsumptionCosts []*entities.CustomerConsumptionDatedCosts
	for _, consumptionCustomerPlanCost := range consumptionCustomerCosts {
		customerConsumptionDatedCosts := &entities.CustomerConsumptionDatedCosts{}
		var consumptionDatedCostsArray []*entities.ConsumptionDatedCosts
		customerConsumptionDatedCosts.ExternalCustomerID = consumptionCustomerPlanCost.ExternalCustomerID
		customerConsumptionDatedCosts.CustomerName = consumptionCustomerPlanCost.CustomerName
		for _, consumptionCustomerDatedCost := range consumptionCustomerPlanCost.ConsumptionCustomerDatedCosts {
			consumptionDatedCosts := &entities.ConsumptionDatedCosts{}
			consumptionDatedCosts.ToDate = consumptionCustomerDatedCost.ToDate
			consumptionDatedCosts.FromDate = consumptionCustomerDatedCost.FromDate
			var serviceConsumptionCosts []*entities.ServiceConsumptionCost
			for _, customerPerPlanCost := range consumptionCustomerDatedCost.CustomerPerPlanCosts {
				for _, servicePerPlanCost := range customerPerPlanCost.ServicePerPlanCosts {
					serviceConsumptionCost := &entities.ServiceConsumptionCost{
						ServiceUID:     servicePerPlanCost.ServiceUID,
						ServiceName:    servicePerPlanCost.ServiceName,
						Charges:        servicePerPlanCost.Charges,
						CurrencyCode:   customerPerPlanCost.CurrencyCode,
						CurrencySymbol: money.GetCurrency(strings.ToUpper(customerPerPlanCost.CurrencyCode)).Grapheme,
					}
					consumptionDatedCosts.TotalCharges = consumptionDatedCosts.TotalCharges + servicePerPlanCost.Charges
					consumptionDatedCosts.CurrencyCode = serviceConsumptionCost.CurrencyCode
					consumptionDatedCosts.CurrencySymbol = serviceConsumptionCost.CurrencySymbol
					log.Infof("getMonthlyByCustomer: serviceConsumptionCost %v  to  %v with service : %v", consumptionCustomerDatedCost.FromDate, consumptionCustomerDatedCost.ToDate, *serviceConsumptionCost)
					serviceConsumptionCosts = append(serviceConsumptionCosts, serviceConsumptionCost)
				}
			}
			consumptionDatedCosts.ServiceConsumptionCosts = serviceConsumptionCosts
			consumptionDatedCostsArray = append(consumptionDatedCostsArray, consumptionDatedCosts)
		}
		customerConsumptionDatedCosts.ConsumptionDatedCosts = consumptionDatedCostsArray
		customerConsumptionCosts = append(customerConsumptionCosts, customerConsumptionDatedCosts)
	}
	consumptionResponse.CustomerConsumptionCosts = customerConsumptionCosts
	apiResponse := entities.ApiResponse{Pagination: pagination}
	apiResponse.Result = consumptionResponse
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
	log.Infof("Exiting getMonthlyByCustomer")

}
