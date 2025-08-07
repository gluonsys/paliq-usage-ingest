package usage_file_ingester

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/paliq_errors"
	"strconv"
	"strings"

	"github.com/aws/smithy-go/time"
	log "github.com/sirupsen/logrus"
)

const (
	FixedColumnTimestamp         = "timestamp"
	FixedColumnEventID           = "event_id"
	FixedColumnCustomerAccountID = "customer_account_id"
	FixedColumnMeterGroup        = "meter_group"
	FixedColumnMeterKey          = "meter_key"
	AttributeMeterValue          = "value"
)

func (f *FileIngester) isValid(row *entities.MetricRecord) bool {
	// At least one of the metric group or metric key should be present
	if row.MeterKey == nil && row.MeterGroup == nil {
		return false
	}

	if row.MeterKey != nil && strings.TrimSpace(*row.MeterKey) == "" {
		return false
	}

	if row.MeterGroup != nil && strings.TrimSpace(*row.MeterGroup) == "" {
		return false
	}

	meterValue, found := row.Attributes[AttributeMeterValue]

	if !found {
		return false
	}

	switch t := meterValue.(type) {
	case int:
	case float32:
	case float64:
	case int8:
	case int16:
	case int32:
		break
	default:
		log.Errorf(" attribute: %s should be a numeric type but is %s", AttributeMeterValue, t)
		return false
	}
	return true
}

func (f *FileIngester) fromJson(recordLine []byte) (*entities.MetricRecord, error) {
	metricRecord := entities.MetricRecord{}
	err := json.Unmarshal(recordLine, &metricRecord)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrInvalidJsonFileFormat, err)
	}
	if !f.isValid(&metricRecord) {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrInvalidFieldType, err)
	}
	return &metricRecord, nil
}

func (f *FileIngester) fromCSV(recordLine []byte) (*entities.MetricRecord, error) {
	columns, err := csv.NewReader(bytes.NewReader(recordLine)).Read()
	meterGroup := ""
	columnsDone := make(map[string]bool)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrInvalidCSVFileFormat, err)
	}
	if len(columns) != len(f.csvColumnIndex) {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrInvalidCSSVRow)
	}

	metricRecord := entities.MetricRecord{}
	metricRecord.ExternalCustomerID = &columns[f.csvColumnIndex[FixedColumnCustomerAccountID]]
	metricRecord.EventID = &columns[f.csvColumnIndex[FixedColumnEventID]]
	timeStamp := columns[f.csvColumnIndex[FixedColumnTimestamp]]
	log.Debugf("EventTimeStampInCSV: %s", timeStamp)
	metricRecord.Time, err = time.ParseDateTime(timeStamp)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrInvalidTimeFormat, err)
	}
	if strings.TrimSpace(columns[f.csvColumnIndex[FixedColumnMeterKey]]) != "" {
		metricRecord.MeterKey = &columns[f.csvColumnIndex[FixedColumnMeterKey]]
		meterGroup = *metricRecord.MeterKey
	}

	meterValueString := strings.TrimSpace(columns[f.csvColumnIndex[*metricRecord.MeterKey]])

	if meterValueString == "" {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrInvalidMeterValue)
	}
	meterValue, err := strconv.ParseFloat(meterValueString, 64)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrInvalidMeterValue)
	}

	if meterGroup == "" {
		return nil, fmt.Errorf("atleast one of metergroup or key needs to be present: %s: %w", paliq_errors.ErrInvalidCSSVRow)
	}

	columnsDone[FixedColumnCustomerAccountID] = true
	columnsDone[FixedColumnEventID] = true
	columnsDone[FixedColumnTimestamp] = true
	columnsDone[FixedColumnMeterGroup] = true
	columnsDone[FixedColumnMeterKey] = true
	columnsDone[*metricRecord.MeterKey] = true
	attributeMap := make(map[string]interface{})
	attributeMap[AttributeMeterValue] = meterValue
	for columnHeader, index := range f.csvColumnIndex {
		if !columnsDone[columnHeader] {
			attributeValue := columns[index]
			if strings.TrimSpace(attributeValue) == "" {
				continue
			}
			attributeMap[columnHeader] = attributeValue
		}
	}
	metricRecord.Attributes = attributeMap
	if !f.isValid(&metricRecord) {
		return nil, fmt.Errorf("%s: %w", paliq_errors.ErrInvalidFieldType, err)
	}
	return &metricRecord, nil
}
