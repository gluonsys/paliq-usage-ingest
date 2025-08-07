package usage_api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/Rhymond/go-money"
	"github.com/go-chi/chi/v5"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/costs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/dal/paliq"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"sort"
	"strconv"
	"strings"
	"time"
)

func (uh *UsageHandler) v1GetCustomerServiceUsageCostDetail(writer http.ResponseWriter, request *http.Request) {
	_, companyID, err := getUserIDCompanyIDFromContext(request.Context())
	if err != nil {
		log.Errorf(" v1GetCustomerServiceUsageCostDetail: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	externalCustomerID := chi.URLParam(request, customerIdParam)
	log.Debugf("got externalCustomerID param %s", externalCustomerID)
	if strings.TrimSpace(externalCustomerID) == "" {
		log.Errorf("Missing externalCustomerID for Company: %d ", companyID)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	var fromDate time.Time
	now := time.Now().In(utils.DefaultTimeZone)
	from := chi.URLParam(request, fromParam)
	if from == "" {
		from = "2"
	}
	monthsBack, err := strconv.Atoi(from)
	if err != nil { // try date rfc 33369
		fromDate, err = time.Parse(time.RFC3339, from)
		if err != nil { // Neither months back, nor proper date
			fromDate = utils.RoundDownToMonthStart(now, 2, utils.DefaultTimeZone)
		}
	} else {
		fromDate = utils.RoundDownToMonthStart(now, monthsBack, utils.DefaultTimeZone)
	}

	pageSize, pageNumber := getPageSizeAndNumber(*request)
	log.Infof("GetCustomerUsageGroupedByMeter: start:%s,  end:%s", fromDate.String(), now.String())
	usages, err := uh.db.GetCustomerUsageGroupedByMeter(request.Context(),
		dal.GetCustomerUsageGroupedByMeterParams{
			CompanyID:          companyID,
			ExternalCustomerID: externalCustomerID,
			StartDate:          fromDate,
			EndDate:            now,
		})

	if err != nil {
		log.Errorf(" v1GetCustomerServiceUsageCostDetail: GetCustomerUsageGroupedByMeter..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	log.Infof("GetCustomerUsageGroupedByMeter  returned %d records ", len(usages))

	customerToPlans, metersToServiceMap, err := costs.GetExternalCustomerIDToPricingPlanMaps(request.Context(), uh.db, companyID)

	detailResponse := entities.CustomerServicesUsagesDetailedResponse{
		ExternalCustomerID: externalCustomerID,
	}

	var windowedServices []*entities.WindowedServiceUsages
	timeToServiceToUsage := make(map[time.Time]map[string]map[string]*entities.CustomerMeterUsageCost)

	var serviceIDToServiceDetail map[string]dal.Service
	var meterKeyToMeterDetail map[string]dal.GetAllServiceMetersByCompanyRow
	customerPreDiscountTotal := int64(0)
	customerEffectiveTotal := int64(0)
	if len(usages) > 0 {
		serviceIDToServiceDetail, err = paliq.GetServiceIDToServiceDetailMap(request.Context(), uh.db, companyID)
		if err != nil {
			log.Errorf(" v1GetCustomerServiceUsageCostDetail: getServiceIDToServiceDetailMap..%v", err)
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
		meterKeyToMeterDetail, err = paliq.GetMeterKeyToMeterDetailMap(request.Context(), uh.db, companyID)
		if err != nil {
			log.Errorf(" v1GetCustomerServiceUsageCostDetail: getMeterKeyToMeterDetailMap..%v", err)
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
	for _, usage := range usages {
		usage.UsageMonth = time.Date(usage.UsageMonth.Year(), usage.UsageMonth.Month(), usage.UsageMonth.Day(),
			usage.UsageMonth.Hour(), usage.UsageMonth.Minute(), usage.UsageMonth.Second(), usage.UsageMonth.Nanosecond(),
			utils.DefaultTimeZone)
		detailResponse.CustomerName = usage.Name
		serviceID, found := metersToServiceMap[usage.MeterKey]
		if !found {
			log.Errorf(" did not find a service corresponding to the meter %s", usage.MeterKey)
			continue
		}
		monthlyServicesUsages, found := timeToServiceToUsage[usage.UsageMonth]
		log.Infof("usageMonth:-->: %s,  usageValue:-->: %f  meterKey:%s", usage.UsageMonth.String(), usage.UsageValue, usage.MeterKey)
		if !found {
			monthlyServicesUsages = make(map[string]map[string]*entities.CustomerMeterUsageCost)
			timeToServiceToUsage[usage.UsageMonth] = monthlyServicesUsages
		}
		serviceUsages, found := monthlyServicesUsages[serviceID]
		if !found {
			serviceUsages = make(map[string]*entities.CustomerMeterUsageCost)
			monthlyServicesUsages[serviceID] = serviceUsages
		}
		meterUsage, found := serviceUsages[usage.MeterKey]
		if !found {
			meterUsage = &entities.CustomerMeterUsageCost{MeterKey: usage.MeterKey}
			serviceUsages[usage.MeterKey] = meterUsage
		}
		meterUsage.UsageQty = meterUsage.UsageQty + usage.UsageValue
	}

	log.Infof(" map:%v", timeToServiceToUsage)
	for month, serviceToUsages := range timeToServiceToUsage {
		monthPreDiscountTotal := int64(0)
		monthEffectiveTotal := int64(0)
		log.Infof("month:%s", month)
		windowedService := entities.WindowedServiceUsages{
			ServiceWindow: entities.TimeWindow{StartAt: month, EndAt: month.AddDate(0, 1, 0)},
			Status:        "Bill Paid",
		}
		if now.Before(windowedService.ServiceWindow.EndAt) {
			windowedService.ServiceWindow.EndAt = now
			windowedService.Status = ""
		}
		var serviceUsageDetails []*entities.CustomerServiceUsageDetail
		for serviceID, serviceUsages := range serviceToUsages {
			serviceDetail, found := serviceIDToServiceDetail[serviceID]
			if !found {
				log.Errorf(" did not find a serviceUsageDetail detail corresponding to the month %s", month)
				continue
			}
			servicePreDiscountTotal := int64(0)
			serviceEffectiveTotal := int64(0)
			serviceUsageDetail := &entities.CustomerServiceUsageDetail{ServiceName: serviceDetail.Name}
			if serviceDetail.ExternalSkuCode.Valid {
				serviceUsageDetail.ServiceSKU = serviceDetail.ExternalSkuCode.String
			}
			serviceUsageDetail.ServiceName = serviceDetail.Name
			var meterUsageDetails []*entities.CustomerMeterUsageCost
			for meterKey, meterCost := range serviceUsages {
				meterDetail, found := meterKeyToMeterDetail[meterKey]
				if !found {
					log.Errorf(" did not find a meter detail corresponding to the meter key %s", meterKey)
					continue
				}

				meterCost.MeterKey = meterDetail.MeterKey.String
				meterCost.MeterName = meterDetail.Name
				log.Infof("meterKey:%s meterCost :%v", meterKey, meterCost)
				preDiscountCost, effectiveCost, planUsed, allowancesSum, groupedAllowances, err := costs.
					CalculateUsageCosts(request.Context(), uh.db, uh.PgxConn, companyID, externalCustomerID, serviceID,
						meterKey, meterCost.UsageQty, customerToPlans)
				meterCost.Allowance = allowancesSum
				meterCost.GroupedAllowances = groupedAllowances
				if err != nil {
					log.Errorf("v1GetCustomerServiceUsageCostDetail: CalculateUsageCosts %v", err)
					continue
				}
				log.Infof("externalCustomerID:%s, meter:%s, preDiscountCharge:%s,  postDiscountCharge:%s", externalCustomerID, meterKey, preDiscountCost.Display(), effectiveCost.Display())

				detailResponse.CurrencyCode = planUsed.BillingCurrency
				detailResponse.CurrencySymbol = money.GetCurrency(strings.ToUpper(planUsed.BillingCurrency)).Grapheme
				servicePreDiscountTotal = servicePreDiscountTotal + preDiscountCost.Amount()
				serviceEffectiveTotal = serviceEffectiveTotal + effectiveCost.Amount()
				monthPreDiscountTotal = monthPreDiscountTotal + preDiscountCost.Amount()
				monthEffectiveTotal = monthEffectiveTotal + effectiveCost.Amount()
				customerPreDiscountTotal = customerPreDiscountTotal + preDiscountCost.Amount()
				customerEffectiveTotal = customerEffectiveTotal + effectiveCost.Amount()
				meterCost.Charges = utils.CentsToDollar(preDiscountCost.Amount())
				meterCost.Discount = utils.CentsToDollar(preDiscountCost.Amount() - effectiveCost.Amount())
				serviceUsageDetail.PlanStartDate = planUsed.StartDate.In(utils.DefaultTimeZone)
				serviceUsageDetail.PlanEndDate = planUsed.EndDate.In(utils.DefaultTimeZone)
				serviceUsageDetail.PlanName = planUsed.Name
				meterUsageDetails = append(meterUsageDetails, meterCost)
				var discountPercent float64
				planUsed.DiscountPercent.AssignTo(&discountPercent)
				serviceUsageDetail.DiscountPercent = discountPercent
			}
			serviceUsageDetail.MeterUsageCosts = meterUsageDetails
			serviceUsageDetail.Charges = utils.CentsToDollar(servicePreDiscountTotal)
			serviceUsageDetail.Discount = utils.CentsToDollar(servicePreDiscountTotal - serviceEffectiveTotal)
			serviceUsageDetails = append(serviceUsageDetails, serviceUsageDetail)
		}
		windowedService.CustomerServiceUsages = serviceUsageDetails
		windowedServices = append(windowedServices, &windowedService)
		windowedService.Charges = utils.CentsToDollar(monthPreDiscountTotal)
		windowedService.Discount = utils.CentsToDollar(monthPreDiscountTotal - monthEffectiveTotal)
	}

	sort.Slice(windowedServices, func(i, j int) bool {
		return windowedServices[i].ServiceWindow.StartAt.Before(windowedServices[j].ServiceWindow.StartAt)
	})
	creditAvailable, _ := uh.db.GetTotalAvailableCreditsByExternalCustomerID(request.Context(),
		dal.GetTotalAvailableCreditsByExternalCustomerIDParams{
			CompanyID:    companyID,
			ExternalGuid: sql.NullString{Valid: true, String: externalCustomerID},
		})
	creditBought, _ := uh.db.GetTotalBoughtCreditsByExternalCustomerID(request.Context(),
		dal.GetTotalBoughtCreditsByExternalCustomerIDParams{
			CompanyID:    companyID,
			ExternalGuid: sql.NullString{Valid: true, String: externalCustomerID},
		})

	detailResponse.CreditLeft = utils.CentsToDollar(creditAvailable)
	detailResponse.CreditBought = utils.CentsToDollar(creditBought)
	detailResponse.CreditExpired = uh.getCreditExpiredDate(request.Context(), companyID, externalCustomerID)
	pageStartAt, pageEndAt, pagination := utils.BuildPagination(pageNumber, pageSize,
		len(windowedServices), v1UsageContext, fmt.Sprintf("/get-usages-by-customer/%s/%s", externalCustomerID, from))
	apiResponse := entities.ApiResponse{}
	detailResponse.Charges = utils.CentsToDollar(customerPreDiscountTotal)
	detailResponse.Discount = utils.CentsToDollar(customerPreDiscountTotal - customerEffectiveTotal)
	detailResponse.Services = windowedServices[pageStartAt:pageEndAt]
	apiResponse.Result = detailResponse
	apiResponse.Pagination = &pagination

	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}

func (uh *UsageHandler) getCreditExpiredDate(ctx context.Context, companyID int64, externalCustomerID string) *time.Time {
	credits, err := uh.db.GetCreditRecordsByExternalCustomerID(ctx,
		dal.GetCreditRecordsByExternalCustomerIDParams{
			CompanyID:    companyID,
			ExternalGuid: sql.NullString{Valid: true, String: externalCustomerID},
		})
	if err != nil {
		return nil
	}
	latest := time.UnixMilli(0)
	for _, credit := range credits {
		if credit.CreditAmount > 0.0 {
			return nil
		}
		if credit.DateUpdated.After(latest) {
			latest = credit.DateUpdated
		}
	}
	if latest.UnixMilli() == 0 {
		return nil
	}
	return &latest
}
