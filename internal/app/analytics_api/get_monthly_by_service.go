package analytics_api

import (
	"encoding/json"
	"github.com/Rhymond/go-money"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"strings"
)

type ServiceInfo struct {
	ServiceUID  string `json:"service_uid"`
	ServiceName string `json:"service_name"`
}

func (ah *AnalyticsHandler) getMonthlyByService(writer http.ResponseWriter, request *http.Request) {
	log.Infof("Entering getMonthlyByService")
	consumptionCustomerCosts, pagination := ah.getMonthlyConsumption(writer, request, true, getMonthlyConsumptionByService)
	consumptionResponse := entities.ConsumptionByServiceResponse{}
	fromToServiceToCustomerCosts := make(map[entities.TimeWindow]map[ServiceInfo][]*entities.CustomerServiceCost)
	var serviceConsumptionDatedCostsArray []*entities.ServiceConsumptionDatedCosts
	b, err := json.Marshal(consumptionCustomerCosts)
	log.Infof("consumptionCustomerCosts: %s", string(b))
	for _, consumptionCustomerPlanCost := range consumptionCustomerCosts {
		log.Infof("consumptionCustomerPlanCost : %v", len(consumptionCustomerPlanCost.ConsumptionCustomerDatedCosts))
		for _, consumptionCustomerDatedCost := range consumptionCustomerPlanCost.ConsumptionCustomerDatedCosts {
			timeWindow := entities.TimeWindow{StartAt: consumptionCustomerDatedCost.FromDate, EndAt: consumptionCustomerDatedCost.ToDate}
			serviceToCustomerCosts, found := fromToServiceToCustomerCosts[timeWindow]
			log.Infof("ByServiceTimeWindow: %v, found: %v", timeWindow, found)
			if !found {
				serviceToCustomerCosts = make(map[ServiceInfo][]*entities.CustomerServiceCost)
				fromToServiceToCustomerCosts[timeWindow] = serviceToCustomerCosts
			}
			log.Infof("ByServiceTimeWindow: %v fromToServiceToCustomerCosts[timeWindow] :%v, and serviceToCustomerCosts :%v ", timeWindow, fromToServiceToCustomerCosts[timeWindow], serviceToCustomerCosts)
			for _, customerPerPlanCost := range consumptionCustomerDatedCost.CustomerPerPlanCosts {
				for _, servicePerPlanCost := range customerPerPlanCost.ServicePerPlanCosts {
					serviceInfo := ServiceInfo{ServiceUID: servicePerPlanCost.ServiceUID, ServiceName: servicePerPlanCost.ServiceName}
					_, found := serviceToCustomerCosts[serviceInfo]
					if !found {
						serviceToCustomerCosts[serviceInfo] = []*entities.CustomerServiceCost{}
					}

					serviceCustomerCost := entities.CustomerServiceCost{
						ExternalCustomerID: consumptionCustomerPlanCost.ExternalCustomerID,
						CurrencyCode:       customerPerPlanCost.CurrencyCode,
						CurrencySymbol:     money.GetCurrency(strings.ToUpper(customerPerPlanCost.CurrencyCode)).Grapheme,
						Charges:            servicePerPlanCost.Charges,
						CustomerName:       consumptionCustomerPlanCost.CustomerName,
					}
					log.Infof("ByServiceTimeWindow: %v serviceCustomerCost: %v", timeWindow, serviceCustomerCost)
					serviceToCustomerCosts[serviceInfo] = append(serviceToCustomerCosts[serviceInfo], &serviceCustomerCost)
				}
			}
			log.Infof("ByServiceTimeWindow: %v fromToServiceToCustomerCosts[timeWindow]2 :%v, and serviceToCustomerCosts :%v ", timeWindow, fromToServiceToCustomerCosts[timeWindow], serviceToCustomerCosts)
		}
	}

	for k, v := range fromToServiceToCustomerCosts {
		serviceConsumptionDatedCosts := &entities.ServiceConsumptionDatedCosts{
			FromDate: k.StartAt,
			ToDate:   k.EndAt,
		}
		var serviceConsumptionCostsArray []*entities.ServiceConsumptionCosts
		for serviceInfo, costs := range v {
			serviceConsumptionCosts := &entities.ServiceConsumptionCosts{
				ServiceUID:  serviceInfo.ServiceUID,
				ServiceName: serviceInfo.ServiceName,
			}
			for _, cost := range costs {
				serviceConsumptionCosts.CustomerServiceCosts = append(serviceConsumptionCosts.CustomerServiceCosts, cost)
				serviceConsumptionDatedCosts.TotalCharges = serviceConsumptionDatedCosts.TotalCharges + cost.Charges
				serviceConsumptionDatedCosts.CurrencyCode = cost.CurrencyCode
				serviceConsumptionDatedCosts.CurrencySymbol = cost.CurrencySymbol
			}
			serviceConsumptionCostsArray = append(serviceConsumptionCostsArray, serviceConsumptionCosts)
		}
		serviceConsumptionDatedCosts.ServiceConsumptionCosts = serviceConsumptionCostsArray
		serviceConsumptionDatedCostsArray = append(serviceConsumptionDatedCostsArray, serviceConsumptionDatedCosts)
	}
	consumptionResponse.ServiceConsumptionDatedCosts = serviceConsumptionDatedCostsArray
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
