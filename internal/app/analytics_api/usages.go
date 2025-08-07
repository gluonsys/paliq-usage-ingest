package analytics_api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"math"
	"net/http"
	"paliq-usage/internal/pkg/costs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/dal/paliq"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"sort"
	"time"
)

const (
	PricingPlanStatusActive = "active"
)

type CustomersUsageGroupedByCustomerAndTimeWindow struct {
	TimeWindow         entities.TimeWindow `json:"time_window"`
	CompanyID          int64               `json:"company_id"`
	Name               string              `json:"name"`
	Uid                uuid.NullUUID       `json:"uid"`
	ExternalCustomerID string              `json:"external_customer_id"`
	MeterGroup         string              `json:"meter_group"`
	MeterKey           string              `json:"meter_key"`
	UsageValue         float64             `json:"usage_value"`
	LastUpdated        time.Time           `json:"last_updated"`
}

func (ah *AnalyticsHandler) getMonthlyConsumption(writer http.ResponseWriter, request *http.Request, paginate bool, serviceUrl string) ([]*entities.ConsumptionCustomerPlanCosts, *entities.Pagination) {
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	var pagination *entities.Pagination
	var pageSize, pageNumber int
	if err != nil {
		log.Errorf(" getMonthlyConsumption: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return nil, nil
	}
	consumptionRequest := entities.ConsumptionRequest{}
	d := json.NewDecoder(request.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&consumptionRequest); err != nil {
		log.Errorf("Incorrect monthly consumpyion request json format !%s", err)
		writer.WriteHeader(http.StatusBadRequest)
		return nil, nil
	}
	if consumptionRequest.Granularity == nil {
		consumptionRequest.Granularity = &utils.GranularityMonth
	}

	servicesToFilter := make(map[string]bool)
	for _, serviceID := range consumptionRequest.ServiceIds {
		servicesToFilter[serviceID] = true
	}
	fromDate, toDate := consumptionRequest.FromDate, consumptionRequest.ToDate
	log.Debugf("fromDate,toDate :%v, %v", fromDate, toDate)
	if fromDate == nil || toDate == nil {
		now := time.Now()
		sizMonthsBack := utils.RoundDownToMonthStart(now, 7, utils.DefaultTimeZone)
		fromDate = &sizMonthsBack
		thisMonthStart := utils.RoundDownToMonthStart(now, 1, utils.DefaultTimeZone)
		toDate = &thisMonthStart
		consumptionRequest.FromDate = fromDate
		consumptionRequest.ToDate = toDate
	}

	if consumptionRequest.Granularity == nil {
		consumptionRequest.Granularity = &utils.GranularityMonth
	}
	if serviceUrl == getMonthlyConsumptionByService || serviceUrl == getMonthlyConsumptionByCustomer {
		if *consumptionRequest.Granularity == utils.GranularityHour ||
			*consumptionRequest.Granularity == utils.GranularityWeek ||
			*consumptionRequest.Granularity == utils.Granularity30Minutes ||
			*consumptionRequest.Granularity == utils.Granularity15Minutes {
			consumptionRequest.Granularity = &utils.GranularityDay
		}
	}

	if paginate {
		pageSize, pageNumber = utils.GetPageSizeAndNumber(*request)
		fromDate, toDate = calculateQueryWindowFromAndToDates(pageSize, pageNumber, *consumptionRequest.Granularity, *fromDate, *toDate)
		pagination = &entities.Pagination{TotalCount: getTotalAllowedRecords(*consumptionRequest.FromDate, *consumptionRequest.ToDate, *consumptionRequest.Granularity)}
		links := entities.Links{First: fmt.Sprintf(linkTemplate, serviceUrl, pageSize, 1)}
		if pageNumber != 1 {
			links.Previous = fmt.Sprintf(linkTemplate, serviceUrl, pageSize, pageNumber-1)
		}
		lastPageFunc := func() int {
			if pagination.TotalCount%pageSize == 0 {
				return pagination.TotalCount / pageSize
			} else {
				return pagination.TotalCount/pageSize + 1
			}
		}
		lastPage := lastPageFunc()
		links.Last = fmt.Sprintf(linkTemplate, serviceUrl, pageSize, lastPage)
		if pageNumber < lastPage {
			links.Next = fmt.Sprintf(linkTemplate, serviceUrl, pageSize, pageNumber+1)
		}
		pagination.Links = links
		log.Debugf("Calculated FromDate:%v, ToDate:%v", *fromDate, *toDate)
	}
	customerToActivePricingPlansAndMetricToServiceMap, err := costs.GetCompanyActivePricingPlansAndMetricToServiceMap(request.Context(), ah.db, companyID)
	serviceToMetricsMap := getAllServicesToMetersMap(customerToActivePricingPlansAndMetricToServiceMap)
	customerToTimeWindowToMeterUsageMap := ah.makeCustomerToPeriodToMeterUsageMap(request.Context(), companyID, pageSize, *fromDate, *toDate, &consumptionRequest, serviceToMetricsMap, customerToActivePricingPlansAndMetricToServiceMap)
	customerUsages, err := ah.getCustomerUsages(request.Context(), companyID, *fromDate, *toDate, consumptionRequest, serviceToMetricsMap)

	if err != nil {
		log.Errorf("getCustomerUsages %v ", err)
		if err.Error() == unsupportedGranularity {
			writer.WriteHeader(http.StatusBadRequest)
		} else {
			writer.WriteHeader(http.StatusInternalServerError)
		}
		return nil, nil
	}

	b, err := json.Marshal(customerUsages)
	log.Debugf("customerUsages: %s", string(b))

	if err != nil {
		log.Errorf("getCompanyPricingPlansAndMetricToServiceMap %v ", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return nil, nil
	}
	for _, customerUsage := range customerUsages {
		periodToMeterToUsage, found := customerToTimeWindowToMeterUsageMap[customerUsage.ExternalCustomerID]
		if !found {
			periodToMeterToUsage = make(map[entities.TimeWindow]map[string]float64)
			customerToTimeWindowToMeterUsageMap[customerUsage.ExternalCustomerID] = periodToMeterToUsage
		}
		meterToUsage, found := periodToMeterToUsage[customerUsage.TimeWindow]

		if !found {
			meterToUsage = make(map[string]float64)
			periodToMeterToUsage[customerUsage.TimeWindow] = meterToUsage
		}
		meterToUsage[customerUsage.MeterKey] = customerUsage.UsageValue
		log.Infof("Meter %s, Usage: %v", customerUsage.MeterKey, customerUsage.UsageValue)
	}

	log.Debugf("customerToTimeWindowToMeterUsageMap2: %v", customerToTimeWindowToMeterUsageMap)

	var serviceIDToServiceDetail map[string]dal.Service

	if len(customerToTimeWindowToMeterUsageMap) > 0 {
		serviceIDToServiceDetail, err = paliq.GetServiceIDToServiceDetailMap(request.Context(), ah.db, companyID)
		if err != nil {
			log.Errorf(" getMonthlyConsumption: getServiceIDToServiceDetailMap..%v", err)
			writer.WriteHeader(http.StatusInternalServerError)
			return nil, nil
		}
	}

	var consumptionCustomerCosts []*entities.ConsumptionCustomerPlanCosts
	log.Debugf("customerToTimeWindowToMeterUsageMap lenght %d", len(customerToTimeWindowToMeterUsageMap))
	for externalCustomerID, timeWindowToMeterUsageMap := range customerToTimeWindowToMeterUsageMap {
		customerActivePricingPlansAndMetricToServiceMap := customerToActivePricingPlansAndMetricToServiceMap[externalCustomerID]
		pricingPlans := customerActivePricingPlansAndMetricToServiceMap.PricingPlans
		metricsToServiceIDMap := customerActivePricingPlansAndMetricToServiceMap.MetricsToServiceIDs
		metricToPlanToMeterPricing := customerActivePricingPlansAndMetricToServiceMap.MetricToPlanToMeterPricing
		log.Debugf("timeWindowToMeterUsageMap lenght %d", len(timeWindowToMeterUsageMap))
		customerPlansCosts := &entities.ConsumptionCustomerPlanCosts{
			ExternalCustomerID: externalCustomerID,
			CustomerName:       customerActivePricingPlansAndMetricToServiceMap.CustomerName,
		}
		var customerPlansDatedCostsArray []*entities.ConsumptionCustomerDatedPlanCosts
		for timeWindow, meterToUsage := range timeWindowToMeterUsageMap {
			log.Debugf("TimeWindowBegin: %v", timeWindow)
			var customerPerPlanCostsArray []*entities.CustomerPerPlanCosts
		PricingPlan:
			for _, pricingPlan := range pricingPlans {
				serviceIDToServiceUsageCost := make(map[string]*entities.ServicePerPlanCost)
				if pricingPlan.Status != PricingPlanStatusActive {
					log.Debugf("TimeWindow :%v , Inactive pricing plan  %s , planName: %s", timeWindow, pricingPlan.PlanID, pricingPlan.PlanName)
					continue PricingPlan
				} else {
					log.Debugf("TimeWindow :%v, Trying plan %s, planName:%s", timeWindow, pricingPlan.PlanID, pricingPlan.PlanName)
				}
			Meter:
				for meter, usage := range meterToUsage {
					planToMeterPricing, found := metricToPlanToMeterPricing[meter]
					if !found {
						log.Debugf("TimeWindow :%v , No plans found for meter %s", timeWindow, meter)
						continue Meter
					}
					planMeterPricing, found := planToMeterPricing[pricingPlan.PlanID]

					if !found {
						log.Debugf("TimeWindow :%v, The plan %s does not apply to meter %s", timeWindow, pricingPlan.PlanID, meter)
						continue Meter
					} else {
						log.Debugf("TimeWindow :%v, Using plan %s for meter %s and service %s", timeWindow, pricingPlan.PlanID, meter, metricsToServiceIDMap[meter])
					}
					log.Debugf("TimeWindow :%v, metricsToServiceIDMap :%v", timeWindow, metricsToServiceIDMap)
					serviceID := metricsToServiceIDMap[meter]
					servicePerPlanCost, found := serviceIDToServiceUsageCost[serviceID]
					if !found {
						if len(servicesToFilter) > 0 && !servicesToFilter[serviceID] {
							log.Debugf("TimeWindow :%v , Service %s is ignored as its not in the list..", timeWindow, serviceID)
							continue Meter
						}
						servicePerPlanCost = &entities.ServicePerPlanCost{
							ServiceUID:  metricsToServiceIDMap[meter],
							ServiceName: serviceIDToServiceDetail[metricsToServiceIDMap[meter]].Name,
						}
						serviceIDToServiceUsageCost[serviceID] = servicePerPlanCost
					}
					log.Debugf("TimeWindow :%v , Meter: %s, Service: %s", timeWindow, meter, serviceID)
					cost, _, _, _, groupedAllowances, err := costs.CalculatePerPlan(request.Context(), ah.db, ah.PgxConn, companyID, externalCustomerID, usage, planMeterPricing, nil, pricingPlan.CurrencyCode)
					if err != nil {
						log.Errorf("TimeWindow :%v , GetCustomersUsageGroupedByCustomerAndMonth %v ", timeWindow, err)
						//writer.WriteHeader(http.StatusInternalServerError)
						//return nil, nil
						continue
					}
					servicePerPlanCost.ChargesCents = servicePerPlanCost.ChargesCents + cost.Amount()
					meterPerPlanCost := &entities.MeterPerPlanCost{MeterUsage: usage, Allowances: groupedAllowances, MeterName: meter, Charges: utils.CentsToDollar(cost.Amount())}
					servicePerPlanCost.MeterCosts = append(servicePerPlanCost.MeterCosts, meterPerPlanCost)
					log.Debugf("TimeWindow :%v ,servicePerPlanCost.ChargesCents %s, charges%d", timeWindow, servicePerPlanCost.ServiceName, servicePerPlanCost.ChargesCents)
					log.Debugf("TimeWindow :%v , servicePerPlanCost.MeterCosts :%v, length:%d", timeWindow, servicePerPlanCost.ServiceName, len(servicePerPlanCost.MeterCosts))
					log.Debugf("TimeWindow :%v , serviceIDToServiceUsageCost-1 :%v, length:%d", timeWindow, serviceIDToServiceUsageCost, len(serviceIDToServiceUsageCost))
				}
				b, err = json.Marshal(serviceIDToServiceUsageCost)
				log.Debugf("TimeWindow %v, serviceIDToServiceUsageCost: %s for plan: %s", timeWindow, string(b), pricingPlan.PlanName)
				if len(serviceIDToServiceUsageCost) > 0 {
					customerPerPlanCosts := &entities.CustomerPerPlanCosts{PlanID: pricingPlan.PlanID, CurrencyCode: pricingPlan.CurrencyCode, PlanName: pricingPlan.PlanName}
					for serviceID, serviceUsageCost := range serviceIDToServiceUsageCost {
						log.Debugf("TimeWindow :%v , ServiceID: %s, serviceUsageCost :%s", timeWindow, serviceID, serviceUsageCost.ServiceName)
						serviceUsageCost.Charges = utils.CentsToDollar(serviceUsageCost.ChargesCents)
						customerPerPlanCosts.ServicePerPlanCosts = append(customerPerPlanCosts.ServicePerPlanCosts, serviceUsageCost)
						log.Debugf("serviceUsageCost.Charges %s, %f", serviceUsageCost.ServiceName, serviceUsageCost.Charges)
					}
					customerPerPlanCostsArray = append(customerPerPlanCostsArray, customerPerPlanCosts)
					log.Debugf("TimeWindowEnds %v, customerPerPlanCostsArray Length :%d", timeWindow, len(customerPerPlanCostsArray))
				}
			}
			customerPlansDatedCosts := &entities.ConsumptionCustomerDatedPlanCosts{
				FromDate:             timeWindow.StartAt,
				ToDate:               timeWindow.EndAt,
				CustomerPerPlanCosts: customerPerPlanCostsArray,
			}
			customerPlansDatedCostsArray = append(customerPlansDatedCostsArray, customerPlansDatedCosts)
			log.Debugf("TimeWindowEnds %v, customerPlansDatedCostsArray Length :%d", timeWindow, len(customerPlansDatedCostsArray))
		}
		sort.Slice(customerPlansDatedCostsArray, func(i, j int) bool {
			return customerPlansDatedCostsArray[i].FromDate.Before(customerPlansDatedCostsArray[j].FromDate)
		})
		customerPlansCosts.ConsumptionCustomerDatedCosts = customerPlansDatedCostsArray
		consumptionCustomerCosts = append(consumptionCustomerCosts, customerPlansCosts)
	}
	return consumptionCustomerCosts, pagination
}

func (ah *AnalyticsHandler) makeCustomerToPeriodToMeterUsageMap(ctx context.Context, companyID int64, pageSize int, effectiveStart, effectiveEnd time.Time, consumptionRequest *entities.ConsumptionRequest, serviceToMetricsMap map[string][]string, customersActivePricingPlansAndMetricToServiceMap map[string]costs.CustomerActivePricingPlansAndMetricToServiceMap) map[string]map[entities.TimeWindow]map[string]float64 {
	customerToTimeWindowToMeterUsageMap := make(map[string]map[entities.TimeWindow]map[string]float64)
	var customers, services []string
	if len(consumptionRequest.ExternalCustomerIds) == 0 &&
		len(consumptionRequest.ServiceIds) == 0 {
		customers, services = ah.getTopCustomerAndServices(ctx, companyID, *consumptionRequest.FromDate, *consumptionRequest.ToDate, customersActivePricingPlansAndMetricToServiceMap)
	} else if len(consumptionRequest.ExternalCustomerIds) == 0 &&
		len(consumptionRequest.ServiceIds) != 0 {
		customers, services = ah.getTopCustomerForServices(ctx, companyID, *consumptionRequest.FromDate, *consumptionRequest.ToDate, consumptionRequest.ServiceIds, serviceToMetricsMap), consumptionRequest.ServiceIds
	} else if len(consumptionRequest.ExternalCustomerIds) != 0 &&
		len(consumptionRequest.ServiceIds) == 0 {
		customers, services = consumptionRequest.ExternalCustomerIds, getAllServices(serviceToMetricsMap)
	} else {
		customers, services = consumptionRequest.ExternalCustomerIds, consumptionRequest.ServiceIds
	}
	consumptionRequest.ExternalCustomerIds, consumptionRequest.ServiceIds = customers, services

	serviceMetrics := getServicesMeterGroups(services, serviceToMetricsMap)
	var periodStart time.Time
	periodStart = effectiveStart
	log.Debugf("makeCustomerToPeriodToMeterUsageMap: Pagze Size: %d", pageSize)
	for i := 0; i <= pageSize-1; i++ {
		periodEnd := utils.Min(effectiveEnd, utils.GetWindowEnd(periodStart, *consumptionRequest.Granularity))
		timeWindow := entities.TimeWindow{StartAt: periodStart, EndAt: periodEnd}
		log.Debugf("makeCustomerToPeriodToMeterUsageMap: Period: %d, timeWindow: %v", i, timeWindow)
		for _, externalCustomerID := range customers {
			log.Debugf("makeCustomerToPeriodToMeterUsageMap: starting %v windowMap for %s", timeWindow, externalCustomerID)
			timeWindowMap, found := customerToTimeWindowToMeterUsageMap[externalCustomerID]
			if !found {
				timeWindowMap = make(map[entities.TimeWindow]map[string]float64)
				customerToTimeWindowToMeterUsageMap[externalCustomerID] = timeWindowMap
				log.Debugf("makeCustomerToPeriodToMeterUsageMap: Added windowMap for %s", externalCustomerID)
			}
			timeWindowMap[timeWindow] = make(map[string]float64)
			for _, serviceMetric := range serviceMetrics {
				timeWindowMap[timeWindow][serviceMetric] = 0
				log.Debugf("makeCustomerToPeriodToMeterUsageMap: Added metric value 0 for %s", serviceMetric)
			}
		}
		periodStart = periodEnd.Add(1 * time.Second)
		if periodStart.After(consumptionRequest.ToDate.UTC()) {
			break
		}
	}
	log.Debugf("customerToTimeWindowToMeterUsageMap0: %v", customerToTimeWindowToMeterUsageMap)
	return customerToTimeWindowToMeterUsageMap
}
func getAllServices(serviceToMetricsMap map[string][]string) []string {
	var services []string
	for service, _ := range serviceToMetricsMap {
		services = append(services, service)
	}
	return services
}
func (ah *AnalyticsHandler) getTopCustomerAndServices(ctx context.Context, companyID int64, fromDate, toDate time.Time, customersActivePricingPlansAndMetricToServiceMap map[string]costs.CustomerActivePricingPlansAndMetricToServiceMap) ([]string, []string) {
	uniqueCustomers := make(map[string]interface{})
	uniqueServices := make(map[string]interface{})
	topCustomerAndMetrics, _ := ah.db.GetTopCustomerAndServices(ctx, companyID)
	for _, customerAndMetric := range topCustomerAndMetrics {
		customerActivePricingPlansAndMetricToServiceMap, found := customersActivePricingPlansAndMetricToServiceMap[customerAndMetric.ExternalCustomerID]
		if found {
			serviceID, found := customerActivePricingPlansAndMetricToServiceMap.MetricsToServiceIDs[customerAndMetric.MeterKey]
			if found {
				uniqueCustomers[customerAndMetric.ExternalCustomerID] = true
				uniqueServices[serviceID] = true
			}
		}
	}
	return utils.Keys(uniqueCustomers), utils.Keys(uniqueServices)
}

func (ah *AnalyticsHandler) getTopCustomerForServices(ctx context.Context, companyID int64, fromDate, toDate time.Time, serviceIDs []string, serviceToMetricsMap map[string][]string) []string {
	uniqueCustomers := make(map[string]interface{})
	topCustomerAndMetrics, _ := ah.db.GetTopCustomerForServices(ctx,
		dal.GetTopCustomerForServicesParams{
			CompanyID: companyID,
			Column2:   getServicesMeterGroups(serviceIDs, serviceToMetricsMap),
		})
	for _, customerAndMetric := range topCustomerAndMetrics {
		uniqueCustomers[customerAndMetric.ExternalCustomerID] = true
	}
	return utils.Keys(uniqueCustomers)
}

func (ah *AnalyticsHandler) getCustomerUsages(ctx context.Context, companyID int64, start, end time.Time, consumptionRequest entities.ConsumptionRequest, serviceToMetricsMap map[string][]string) ([]CustomersUsageGroupedByCustomerAndTimeWindow, error) {
	if *consumptionRequest.Granularity == utils.GranularityMonth ||
		*consumptionRequest.Granularity == utils.GranularityDay ||
		*consumptionRequest.Granularity == utils.GranularityWeek ||
		*consumptionRequest.Granularity == utils.GranularityHour {
		return ah.getCustomerUsagesNativeGranularity(ctx, companyID, start, end, consumptionRequest, serviceToMetricsMap)
	} else if *consumptionRequest.Granularity == utils.Granularity15Minutes ||
		*consumptionRequest.Granularity == utils.Granularity30Minutes {
		return ah.getCustomerUsagesCustomGranularity(ctx, companyID, start, end, consumptionRequest, serviceToMetricsMap)
	} else {
		log.Errorf("Unsupported usage granularity %s", *consumptionRequest.Granularity)
		return nil, errors.New(unsupportedGranularity)
	}
}

func getServicesMeterGroups(serviceIDs []string, serviceToMetricsMap map[string][]string) []string {
	var allMetrics []string
	for _, serviceID := range serviceIDs {
		serviceMetrics, found := serviceToMetricsMap[serviceID]
		if found {
			allMetrics = append(allMetrics, serviceMetrics...)
		}
	}
	return allMetrics
}

func getAllServicesToMetersMap(customersActivePricingPlansAndMetricToServiceMap map[string]costs.CustomerActivePricingPlansAndMetricToServiceMap) map[string][]string {
	serviceToMetricsMap := make(map[string][]string)
	for _, v := range customersActivePricingPlansAndMetricToServiceMap {
		for metric, service := range v.MetricsToServiceIDs {
			_, found := serviceToMetricsMap[service]
			if !found {
				serviceToMetricsMap[service] = []string{}
			}
			serviceToMetricsMap[service] = append(serviceToMetricsMap[service], metric)
		}
	}
	return serviceToMetricsMap
}

func calculateQueryWindowFromAndToDates(pageSize, pageNumber int, granularity string, inFromDate, inToDate time.Time) (*time.Time, *time.Time) {
	effectiveToDate := inFromDate.UTC()
	effectiveFromDate := inFromDate.UTC()
	switch granularity {
	case utils.GranularityMonth:
		effectiveFromDate = utils.RoundDownToMonthStart(effectiveFromDate, 1, utils.DefaultTimeZone).AddDate(0, (pageNumber-1)*pageSize, 0)
		effectiveToDate = effectiveFromDate.AddDate(0, pageSize, 0)
		if effectiveToDate.After(inToDate.UTC()) {
			effectiveToDate = utils.RoundDownToMonthStart(effectiveToDate, 1, utils.DefaultTimeZone)
			effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity)
		}
	case utils.GranularityHour:
		effectiveFromDate = effectiveFromDate.Truncate(time.Hour).Add(time.Duration((pageNumber-1)*pageSize) * time.Hour)
		effectiveToDate = effectiveFromDate.Add(time.Duration(pageSize) * time.Hour)
		if effectiveToDate.After(inToDate.UTC()) {
			effectiveToDate = effectiveToDate.Truncate(time.Hour)
			effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity)
		}
	case utils.GranularityDay:
		effectiveFromDate = time.Date(effectiveFromDate.Year(), effectiveToDate.Month(), effectiveToDate.Day(), 0, 0, 0, 0, utils.DefaultTimeZone).AddDate(0, 0, (pageNumber-1)*pageSize)
		effectiveToDate = effectiveFromDate.AddDate(0, 0, pageSize)
		if effectiveToDate.After(inToDate.UTC()) {
			effectiveToDate = time.Date(effectiveToDate.Year(), effectiveToDate.Month(), effectiveToDate.Day(), 0, 0, 0, 0, utils.DefaultTimeZone)
			effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity)
		}
	case utils.GranularityWeek:
		year, week := effectiveFromDate.ISOWeek()
		effectiveFromDate = firstDayOfISOWeek(year, week, utils.DefaultTimeZone)
		effectiveFromDate = effectiveFromDate.AddDate(0, 0, 7*(pageNumber-1)*pageSize)
		effectiveToDate = effectiveFromDate.AddDate(0, 0, 7*pageSize)
		if effectiveToDate.After(inToDate.UTC()) {
			year, week = effectiveToDate.ISOWeek()
			effectiveToDate = firstDayOfISOWeek(year, week, utils.DefaultTimeZone)
			effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity)
		}
	case utils.Granularity15Minutes:
		effectiveFromDate = effectiveFromDate.Truncate(15 * time.Minute)
		effectiveFromDate = effectiveFromDate.Add(time.Duration(15*(pageNumber-1)*pageSize) * time.Minute)
		effectiveToDate = effectiveFromDate.Add(time.Duration(15*pageSize) * time.Minute)
		if effectiveToDate.After(inToDate.UTC()) {
			effectiveToDate = effectiveToDate.Truncate(15 * time.Minute)
			effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity)
		}
	case utils.Granularity30Minutes:
		effectiveFromDate = effectiveFromDate.Truncate(30 * time.Minute)
		effectiveFromDate = effectiveFromDate.Add(time.Duration(30*(pageNumber-1)*pageSize) * time.Minute)
		effectiveToDate = effectiveFromDate.Add(time.Duration(30*pageSize) * time.Minute)
		if effectiveToDate.After(inToDate.UTC()) {
			effectiveToDate = effectiveToDate.Truncate(30 * time.Minute)
			effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity)
		}
	}
	effectiveFromDate = utils.Min(effectiveFromDate, inToDate.UTC())
	return &effectiveFromDate, &effectiveToDate
}

func getTotalAllowedRecords(effectiveFromDate, effectiveToDate time.Time, granularity string) int {
	var totalRecords int
	switch granularity {
	case utils.GranularityMonth:
		effectiveFromDate = utils.RoundDownToMonthStart(effectiveFromDate, 1, utils.DefaultTimeZone)
		effectiveToDate = utils.RoundDownToMonthStart(effectiveToDate, 1, utils.DefaultTimeZone)
		effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity).Add(1 * time.Second)
		totalRecords = int(math.Round(effectiveToDate.Sub(effectiveFromDate).Hours() / 24 / 30))
	case utils.GranularityHour:
		effectiveFromDate = effectiveFromDate.Truncate(time.Hour)
		effectiveToDate = effectiveToDate.Truncate(time.Hour)
		effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity).Add(1 * time.Second)
		totalRecords = int(math.Round(effectiveToDate.Sub(effectiveFromDate).Hours()))
	case utils.GranularityDay:
		effectiveFromDate = time.Date(effectiveFromDate.Year(), effectiveToDate.Month(), effectiveToDate.Day(), 0, 0, 0, 0, utils.DefaultTimeZone)
		effectiveToDate = time.Date(effectiveToDate.Year(), effectiveToDate.Month(), effectiveToDate.Day(), 0, 0, 0, 0, utils.DefaultTimeZone)
		effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity).Add(1 * time.Second)
		totalRecords = int(math.Round(effectiveToDate.Sub(effectiveFromDate).Hours() / 24))
	case utils.GranularityWeek:
		year, week := effectiveFromDate.ISOWeek()
		effectiveFromDate = firstDayOfISOWeek(year, week, utils.DefaultTimeZone)
		year, week = effectiveToDate.ISOWeek()
		effectiveToDate = firstDayOfISOWeek(year, week, utils.DefaultTimeZone)
		effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity).Add(1 * time.Second)
		totalRecords = int(math.Round(effectiveToDate.Sub(effectiveFromDate).Hours() / (24 * 7)))
	case utils.Granularity15Minutes:
		effectiveFromDate = effectiveFromDate.Truncate(15 * time.Minute)
		effectiveToDate = effectiveToDate.Truncate(15 * time.Minute)
		effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity).Add(1 * time.Second)
		totalRecords = 4 * int(math.Round(effectiveToDate.Sub(effectiveFromDate).Hours()))
	case utils.Granularity30Minutes:
		effectiveFromDate = effectiveFromDate.Truncate(30 * time.Minute)
		effectiveToDate = effectiveToDate.Truncate(30 * time.Minute)
		effectiveToDate = utils.GetWindowEnd(effectiveToDate, granularity).Add(1 * time.Second)
		totalRecords = 2 * int(math.Round(effectiveToDate.Sub(effectiveFromDate).Hours()))
	}
	return totalRecords
}

func firstDayOfISOWeek(year int, week int, timezone *time.Location) time.Time {
	date := time.Date(year, 0, 0, 0, 0, 0, 0, timezone)
	isoYear, isoWeek := date.ISOWeek()
	for date.Weekday() != time.Monday { // iterate back to Monday
		date = date.AddDate(0, 0, -1)
		isoYear, isoWeek = date.ISOWeek()
	}
	for isoYear < year { // iterate forward to the first day of the first week
		date = date.AddDate(0, 0, 1)
		isoYear, isoWeek = date.ISOWeek()
	}
	for isoWeek < week { // iterate forward to the first day of the given week
		date = date.AddDate(0, 0, 1)
		isoYear, isoWeek = date.ISOWeek()
	}
	return date
}
