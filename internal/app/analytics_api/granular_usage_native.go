package analytics_api

import (
	"context"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"time"

	log "github.com/sirupsen/logrus"
)

func (ah *AnalyticsHandler) getCustomerUsagesNativeGranularity(ctx context.Context, companyID int64, start, end time.Time, consumptionRequest entities.ConsumptionRequest, serviceToMetricsMap map[string][]string) ([]CustomersUsageGroupedByCustomerAndTimeWindow, error) {
	var customerUsagesGrouped []CustomersUsageGroupedByCustomerAndTimeWindow
	if len(consumptionRequest.ServiceIds) == 0 && len(consumptionRequest.ExternalCustomerIds) > 0 {
		customerUsages, err := ah.db.GetCustomersUsageGroupedByCustomerAndTimeWindow(ctx,
			dal.GetCustomersUsageGroupedByCustomerAndTimeWindowParams{
				CompanyID: companyID,
				StartDate: start,
				EndDate:   end,
				Column4:   consumptionRequest.ExternalCustomerIds,
				DateTrunc: *consumptionRequest.Granularity,
			},
		)
		if err != nil {
			return nil, err
		}
		for _, customerUsage := range customerUsages {
			customerUsageGrouped := CustomersUsageGroupedByCustomerAndTimeWindow{
				TimeWindow:         entities.TimeWindow{StartAt: customerUsage.WindowStart, EndAt: utils.GetWindowEnd(customerUsage.WindowStart, *consumptionRequest.Granularity)},
				CompanyID:          customerUsage.CompanyID,
				Name:               customerUsage.Name,
				Uid:                customerUsage.Uid,
				ExternalCustomerID: customerUsage.ExternalCustomerID,
				MeterGroup:         customerUsage.MeterGroup,
				MeterKey:           customerUsage.MeterKey,
				UsageValue:         customerUsage.UsageValue,
				LastUpdated:        customerUsage.LastUpdated,
			}
			customerUsagesGrouped = append(customerUsagesGrouped, customerUsageGrouped)
		}
	} else if len(consumptionRequest.ExternalCustomerIds) == 0 && len(consumptionRequest.ServiceIds) > 0 {
		customerUsages, err := ah.db.GetAllCustomersServiceUsageGroupedByCustomerAndTimeWindow(ctx,
			dal.GetAllCustomersServiceUsageGroupedByCustomerAndTimeWindowParams{
				CompanyID: companyID,
				StartDate: start,
				EndDate:   end,
				Column4:   getServicesMeterGroups(consumptionRequest.ServiceIds, serviceToMetricsMap),
				DateTrunc: *consumptionRequest.Granularity,
			})
		if err != nil {
			return nil, err
		}
		for _, customerUsage := range customerUsages {
			customerUsageGrouped := CustomersUsageGroupedByCustomerAndTimeWindow{
				TimeWindow:         entities.TimeWindow{StartAt: customerUsage.WindowStart, EndAt: utils.GetWindowEnd(customerUsage.WindowStart, *consumptionRequest.Granularity)},
				CompanyID:          customerUsage.CompanyID,
				Name:               customerUsage.Name,
				Uid:                customerUsage.Uid,
				ExternalCustomerID: customerUsage.ExternalCustomerID,
				MeterGroup:         customerUsage.MeterGroup,
				MeterKey:           customerUsage.MeterKey,
				UsageValue:         customerUsage.UsageValue,
				LastUpdated:        customerUsage.LastUpdated,
			}
			log.Infof("customerUsageGrouped: %v", customerUsageGrouped)
			customerUsagesGrouped = append(customerUsagesGrouped, customerUsageGrouped)
		}
	} else if len(consumptionRequest.ExternalCustomerIds) > 0 && len(consumptionRequest.ServiceIds) > 0 {
		customerUsages, err := ah.db.GetCustomersServiceUsageGroupedByCustomerAndTimeWindow(ctx,
			dal.GetCustomersServiceUsageGroupedByCustomerAndTimeWindowParams{
				CompanyID: companyID,
				StartDate: start,
				EndDate:   end,
				Column4:   consumptionRequest.ExternalCustomerIds,
				Column5:   getServicesMeterGroups(consumptionRequest.ServiceIds, serviceToMetricsMap),
				DateTrunc: *consumptionRequest.Granularity,
			})
		if err != nil {
			return nil, err
		}
		for _, customerUsage := range customerUsages {
			customerUsageGrouped := CustomersUsageGroupedByCustomerAndTimeWindow{
				TimeWindow:         entities.TimeWindow{StartAt: customerUsage.WindowStart, EndAt: utils.GetWindowEnd(customerUsage.WindowStart, *consumptionRequest.Granularity)},
				CompanyID:          customerUsage.CompanyID,
				Name:               customerUsage.Name,
				Uid:                customerUsage.Uid,
				ExternalCustomerID: customerUsage.ExternalCustomerID,
				MeterGroup:         customerUsage.MeterGroup,
				MeterKey:           customerUsage.MeterKey,
				UsageValue:         customerUsage.UsageValue,
				LastUpdated:        customerUsage.LastUpdated,
			}
			customerUsagesGrouped = append(customerUsagesGrouped, customerUsageGrouped)
		}
	} else {
		customerUsages, err := ah.db.GetAllCustomersAllServicesUsageGroupedByCustomerAndTimeWindow(ctx,
			dal.GetAllCustomersAllServicesUsageGroupedByCustomerAndTimeWindowParams{
				CompanyID: companyID,
				StartDate: start,
				EndDate:   end,
				DateTrunc: *consumptionRequest.Granularity,
			})
		if err != nil {
			return nil, err
		}
		for _, customerUsage := range customerUsages {
			customerUsageGrouped := CustomersUsageGroupedByCustomerAndTimeWindow{
				TimeWindow:         entities.TimeWindow{StartAt: customerUsage.WindowStart, EndAt: utils.GetWindowEnd(customerUsage.WindowStart, *consumptionRequest.Granularity)},
				CompanyID:          customerUsage.CompanyID,
				Name:               customerUsage.Name,
				Uid:                customerUsage.Uid,
				ExternalCustomerID: customerUsage.ExternalCustomerID,
				MeterGroup:         customerUsage.MeterGroup,
				MeterKey:           customerUsage.MeterKey,
				UsageValue:         customerUsage.UsageValue,
				LastUpdated:        customerUsage.LastUpdated,
			}
			customerUsagesGrouped = append(customerUsagesGrouped, customerUsageGrouped)
		}
	}

	return customerUsagesGrouped, nil
}
