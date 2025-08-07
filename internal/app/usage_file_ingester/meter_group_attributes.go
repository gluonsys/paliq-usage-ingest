package usage_file_ingester

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	log "github.com/sirupsen/logrus"
	"strings"
)

const (
	TypeNumeric = "numeric"
)

func (f *FileIngester) getMetricGroupToAttributeTypeMap(ctx context.Context, companyID int64) (map[string]map[string]string, error) {
	meters, err := f.db.GetAllMetersByCompany(ctx, companyID)
	if err != nil || len(meters) == 0 {
		return nil, errors.New(fmt.Sprintf(" No attribute information available for companyID: %d, , error: %v", companyID, err))
	}
	metricGroupToAttributeTypeMap := map[string]map[string]string{}
	for _, meter := range meters {
		meterGroup := meter.MeterGroup
		if strings.TrimSpace(meter.AggregateOn) != "" {

			attributeTypeMap, found := metricGroupToAttributeTypeMap[meterGroup]
			if !found {
				attributeTypeMap = make(map[string]string)
				attributeTypeMap[strings.ToLower(strings.TrimSpace(meter.AggregateOn))] = TypeNumeric
				metricGroupToAttributeTypeMap[meterGroup] = attributeTypeMap
			} else {
				attributeTypeMap[strings.ToLower(strings.TrimSpace(meter.AggregateOn))] = TypeNumeric
			}
		}
		// we can ignore type check on any other attribute, for now.
	}
	bytes, _ := json.Marshal(metricGroupToAttributeTypeMap)
	log.Debugf("AttrubuteMap: %s", string(bytes))
	if len(metricGroupToAttributeTypeMap) > 0 {
		return metricGroupToAttributeTypeMap, nil
	}
	return nil, errors.New(" no aggregation defined for this company.")

}

func (f *FileIngester) getServiceMeterMetricGroup(meterGroup, meterKey string) string {
	if strings.TrimSpace(meterGroup) == "" {
		return meterKey
	} else {
		return meterGroup
	}
}
