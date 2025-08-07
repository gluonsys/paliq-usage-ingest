package usage_api

import (
	"encoding/json"
	"github.com/Rhymond/go-money"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/costs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"sort"
	"strings"
	"time"
)

type MeterUsage struct {
	Usage     float64
	MeterName string
}

func (uh *UsageHandler) v1GetAllCustomersMonthlyServiceUsageCostSummary(writer http.ResponseWriter, request *http.Request) {
	_, companyID, err := getUserIDCompanyIDFromContext(request.Context())
	if err != nil {
		log.Errorf(" v1GetAllCustomersMonthlyServiceUsageCostSummary: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	pageSize, pageNumber := getPageSizeAndNumber(*request)

	usages, err := uh.db.GetCompanyUsageGroupedByCustomerAndMonth(request.Context(), companyID)

	log.Infof(" GetCompanyUsageGroupedByCustomerAndMonth returned %d records ", len(usages))
	extCustomerIDToServicePlansMap, metersToServiceMap, err := costs.GetExternalCustomerIDToPricingPlanMaps(request.Context(), uh.db, companyID)
	log.Info("extCustomerIDToServicePlansMap: %v", extCustomerIDToServicePlansMap)
	if err != nil {
		log.Errorf(" GetExternalCustomerIDToPricingPlanMaps: ..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	log.Infof("metersToServiceMap: %v", metersToServiceMap)
	for k, v := range metersToServiceMap {
		log.Infof("Key:%s, Value:%v", k, v)
	}
	var summaryResponse entities.CustomersServiceUsagesSummaryResponse
	customerToDiscountPercent := make(map[string]float64)
	customerToTotal := make(map[string]*int64)
	customerToDiscount := make(map[string]*int64)
	customerToCurrency := make(map[string]string)
	customerToSummary := make(map[string]*entities.CustomerServiceUsageSummary)
	customerToMonthToMetersToUsage := make(map[string]map[time.Time]map[string]dal.GetCompanyUsageGroupedByCustomerAndMonthRow)
	var customerSummaries []*entities.CustomerServiceUsageSummary
	for _, usage := range usages {
		monthToMetersToUsage, found := customerToMonthToMetersToUsage[usage.ExternalCustomerID]
		if !found {
			monthToMetersToUsage = make(map[time.Time]map[string]dal.GetCompanyUsageGroupedByCustomerAndMonthRow)
			metersToUsage := make(map[string]dal.GetCompanyUsageGroupedByCustomerAndMonthRow)
			monthToMetersToUsage[usage.UsageMonth] = metersToUsage
			customerToMonthToMetersToUsage[usage.ExternalCustomerID] = monthToMetersToUsage
		}
		metersToUsage, found := monthToMetersToUsage[usage.UsageMonth]
		if !found {
			metersToUsage = make(map[string]dal.GetCompanyUsageGroupedByCustomerAndMonthRow)
			monthToMetersToUsage[usage.UsageMonth] = metersToUsage
		}
		metersToUsage[usage.MeterKey] = usage

		customerSummary, found := customerToSummary[usage.ExternalCustomerID]
		if !found {
			customerSummary = &entities.CustomerServiceUsageSummary{CustomerName: usage.Name, LastUpdateDate: usage.LastUpdated}
			customerToSummary[usage.ExternalCustomerID] = customerSummary
		} else if customerSummary.LastUpdateDate.Before(usage.LastUpdated) {
			customerSummary.LastUpdateDate = usage.LastUpdated
		}
	}

	for externalCustomerID, monthToMetersToUsage := range customerToMonthToMetersToUsage {
		customerTotal, found := customerToTotal[externalCustomerID]
		if !found {
			total := int64(0)
			customerTotal = &total
			customerToTotal[externalCustomerID] = customerTotal
		}
		customerDiscount, found := customerToDiscount[externalCustomerID]
		if !found {
			discount := int64(0)
			customerDiscount = &discount
			customerToDiscount[externalCustomerID] = customerDiscount
		}
		for _, metersToUsage := range monthToMetersToUsage {
			for meterKey, meterUsage := range metersToUsage {
				serviceUID, found := metersToServiceMap[meterKey]
				if !found {
					log.Errorf(" couldn't find for company %d, service for meter %s", companyID, meterKey)
					continue
				}
				preDiscountCharge, postDiscountCharge, customerPlan, _, _, err := costs.CalculateUsageCosts(request.Context(), uh.db, uh.PgxConn, companyID, externalCustomerID, serviceUID,
					meterKey, meterUsage.UsageValue, extCustomerIDToServicePlansMap)
				if err != nil {
					log.Errorf(" couldn't calculate for company %d, cost for meter %s", companyID, meterKey)
					continue
				}
				if postDiscountCharge.Currency() == nil { //TODO change this to use *money.Money in the return values of CalculateUsageCosts etc
					continue
				}
				log.Infof("externalCustomerID:%s, meter:%s, preDiscountCharge:%s,  postDiscountCharge:%s", externalCustomerID, meterKey, preDiscountCharge.Display(), postDiscountCharge.Display())
				var discountPercent float64
				customerPlan.DiscountPercent.AssignTo(&discountPercent)
				customerToDiscountPercent[externalCustomerID] = discountPercent
				customerToCurrency[externalCustomerID] = postDiscountCharge.Currency().Code
				log.Infof(" meter %s, cost: %s", meterKey, postDiscountCharge.Display())
				*customerTotal = *customerTotal + preDiscountCharge.Amount()
				*customerDiscount = *customerDiscount + (preDiscountCharge.Amount() - postDiscountCharge.Amount())
			}
		}
	}

	for externalCustomerID, total := range customerToTotal {
		_, customerHasAPlan := customerToCurrency[externalCustomerID]
		if !customerHasAPlan {
			continue
		}
		customerSummary, found := customerToSummary[externalCustomerID]
		if found {
			customerSummary.ExternalCustomerID = externalCustomerID
			customerSummary.DiscountPercent = customerToDiscountPercent[externalCustomerID]
			customerSummary.Charges = utils.CentsToDollar(*total)
			customerSummary.CurrencyCode = customerToCurrency[externalCustomerID]
			customerSummary.CurrencySymbol = money.GetCurrency(strings.ToUpper(customerToCurrency[externalCustomerID])).Grapheme
			customerSummary.Discount = utils.CentsToDollar(*customerToDiscount[externalCustomerID])
			customerSummary.TotalCostUnit = *total
			customerSummaries = append(customerSummaries, customerSummary)
		}
	}
	sort.Slice(customerSummaries, func(i, j int) bool {
		return customerSummaries[i].TotalCostUnit > customerSummaries[j].TotalCostUnit
	})

	pageStartAt, pageEndAt, pagination := utils.BuildPagination(pageNumber, pageSize, len(customerSummaries), v1UsageContext, getAllCustomersMonthlyServiceUsageCostSummaryEndpoint)
	apiResponse := entities.ApiResponse{}
	summaryResponse.CustomerServiceUsages = customerSummaries[pageStartAt:pageEndAt]
	apiResponse.Pagination = &pagination
	apiResponse.Result = summaryResponse
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}
