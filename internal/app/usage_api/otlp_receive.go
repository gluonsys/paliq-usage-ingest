package usage_api

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.opentelemetry.io/collector/pdata/pmetric/pmetricotlp"
	"io"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/paliq_errors"
	"paliq-usage/internal/pkg/utils"
	"sort"
	"strconv"
	"strings"
)

const (
	externalCustomerIDKey  = "external-customer-id"
	collectorIDKey         = "collector_uuid"
	paliqGroupByAttribsKey = "paliq_group_by_attribs"
	paliqUUIDPrefix        = "paliq"
	metricTypeAttributeKey = "metricType"
	metricTemporalityKey   = "metricTemporality"
	metricValueKey         = "value"
)

func (uh *UsageHandler) receiveOTPLMetrics(writer http.ResponseWriter, request *http.Request) {
	log.Debug("receiveOTPLMetrics: received otpl metrics..")
	_, companyID, err := getUserIDCompanyIDFromContext(request.Context())
	if err != nil {
		log.Errorf(" receiveOTPLMetrics: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	contentType := request.Header.Get(contentTypeHeader)
	contentEncoding := request.Header.Get(contentEncodingHeader)

	if contentType != protoBufContentType || contentEncoding != contentZipEncoding {
		log.Errorf("for company: %d contentType: %s, contentEncoding: %s", companyID, contentType, contentEncoding)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	buf, err := io.ReadAll(request.Body)
	if err != nil {
		log.Errorf(" error while reading binary otlp data from request from company:%d\n%v", companyID, err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	decBuf := bytes.NewBuffer(buf)
	reader, err := gzip.NewReader(decBuf)
	if err != nil {
		log.Errorf(" error while decompressing otlp metric data.. for company:%d\n%v", companyID, err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	buf, _ = io.ReadAll(reader)
	exportRequest := pmetricotlp.NewExportRequest()
	err = exportRequest.UnmarshalProto(buf)
	if err != nil {
		log.Errorf(" error while unmarshalling otlp metric.. for company:%d\n%v", companyID, err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	err = uh.processOTPLMetrics(request.Context(), companyID, exportRequest)
	if err != nil {
		log.Errorf("error while exporting otlp request..company:%d\n%v", companyID, err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	} else {
		resp, _ := pmetricotlp.NewExportResponse().MarshalProto()
		writer.Header().Set(contentTypeHeader, protoBufContentType)
		_, _ = writer.Write(resp)
		writer.WriteHeader(http.StatusOK)
	}

	log.Debugf("receiveOTPLMetrics: processed otpl metrics for company: %d", companyID)
}

func (uh *UsageHandler) processOTPLMetrics(ctx context.Context, companyID int64, mr pmetricotlp.ExportRequest) error {
	var metricRecords []*entities.MetricRecord
	metrics := mr.Metrics()
	rms := metrics.ResourceMetrics()
	for i := 0; i < rms.Len(); i++ {
		rm := rms.At(i)
		resourceAttributes := rm.Resource().Attributes().AsRaw()
		externalCustomerID, found := resourceAttributes[externalCustomerIDKey].(string)
		if !found || strings.TrimSpace(externalCustomerID) == "" {
			return fmt.Errorf(paliq_errors.ErrOTLPMissingExternalCustomerId)
		}
		scopeMetrics := rm.ScopeMetrics()
		for j := 0; j < scopeMetrics.Len(); j++ {
			scopeMetric := scopeMetrics.At(j)
			scopeName := scopeMetric.Scope().Name()
			if strings.TrimSpace(scopeName) == "" {
				return fmt.Errorf(paliq_errors.ErrOTLPMissingScopeName, companyID)
			}
			for k := 0; k < scopeMetric.Metrics().Len(); k++ {
				scopeMetricMetrics := scopeMetric.Metrics().At(k)
				metricName := scopeMetricMetrics.Name()
				if strings.TrimSpace(metricName) == "" {
					return fmt.Errorf(paliq_errors.ErrOTLPMissingMetricName, companyID, scopeName)
				}
				dataPoints, metricType, metricTemporality, err := uh.getDataPoints(scopeMetricMetrics)
				if err != nil {
					return err
				}
				for l := 0; l < dataPoints.Len(); l++ {
					dataPoint := dataPoints.At(l)
					eventUuid, err := uh.makeDataPointEventID(companyID, scopeName, metricName, externalCustomerID, dataPoint, resourceAttributes)
					if err != nil {
						return err
					}
					metricRecord := uh.makeMetricRecord(eventUuid.String(), companyID, scopeName, metricName, externalCustomerID, metricType, metricTemporality, dataPoint, resourceAttributes)
					if metricRecord != nil {
						metricRecords = append(metricRecords, metricRecord)
					}
				}
			}
		}
	}
	uuID := uuid.New()
	metricsRequest := entities.PutMetricsRequest{JobID: uuID.String(), RequestType: utils.MetricsLoadRequestTypeRest, Metrics: metricRecords}
	log.Debugf("putting in kinesis..")
	// We are assuming all the records are from the same client, and therefore have the
	// same company_id. We use the company id as the partition key for kinesis for now.
	if len(metricsRequest.Metrics) > 0 {
		record, _ := json.Marshal(metricsRequest)
		log.Debugf("receiveOTPLMetrics: record: %s", string(record))
		err := uh.KinesisClient.PutRecord(ctx, string(record), strconv.FormatInt(companyID, 10))
		if err != nil {
			log.Error("Error inserting to the Kinesis Stream..", err)
		}
	}
	log.Debugf("put in kinesis..")
	return nil
}

func (uh *UsageHandler) getDataPoints(metric pmetric.Metric) (pmetric.NumberDataPointSlice, string, string, error) {
	switch metric.Type() {
	case pmetric.MetricTypeSum:
		switch metric.Sum().AggregationTemporality() {
		case pmetric.AggregationTemporalityDelta:
			return metric.Sum().DataPoints(), metric.Type().String(), metric.Sum().AggregationTemporality().String(), nil
		default:
			return pmetric.NumberDataPointSlice{}, metric.Type().String(), metric.Sum().AggregationTemporality().String(), fmt.Errorf(paliq_errors.ErrOTLPMUnsupportedMetricTemporalityType, metric.Type().String(), metric.Sum().AggregationTemporality().String())
		}
	case pmetric.MetricTypeGauge:
		return metric.Gauge().DataPoints(), metric.Type().String(), pmetric.AggregationTemporalityUnspecified.String(), nil
	default:
		return pmetric.NumberDataPointSlice{}, metric.Type().String(), pmetric.AggregationTemporalityUnspecified.String(), fmt.Errorf(paliq_errors.ErrOTLPMUnsupportedMetricType, metric.Type().String())
	}
}

func (uh *UsageHandler) makeDataPointEventID(companyID int64, scopeName, metricName, externalCustomerID string, dataPoint pmetric.NumberDataPoint, resourceAttributes map[string]any) (uuid.UUID, error) {
	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("%s_%s_%s_%d_%s_%s_%s_%s", paliqUUIDPrefix, uh.env, uh.region, companyID, scopeName, metricName, externalCustomerID, dataPoint.StartTimestamp().String()))
	collectorUUID, found := dataPoint.Attributes().AsRaw()[collectorIDKey]
	if !found {
		return uuid.Nil, fmt.Errorf(paliq_errors.ErrOTLPMissingCollectorUuid)
	}
	cUUID, _ := uuid.NewRandomFromReader(bytes.NewReader([]byte(collectorUUID.(string))))
	paliqGroupByAttribs, found := dataPoint.Attributes().AsRaw()[paliqGroupByAttribsKey]
	if found {
		grpByAttribs := strings.Split(paliqGroupByAttribs.(string), ",")
		if len(grpByAttribs) == 0 {
			return uuid.Nil, fmt.Errorf(paliq_errors.ErrOTLPGrpByAttribsMisconfigured)
		}
		sort.Strings(grpByAttribs)
		for _, grpByAttrib := range grpByAttribs {
			grpByAttribValue, found := resourceAttributes[grpByAttrib]
			if !found || strings.TrimSpace(grpByAttribValue.(string)) == "" {
				return uuid.Nil, fmt.Errorf(paliq_errors.ErrOTLPGrpByAttribsMisconfigured)
			}
			builder.WriteString("_")
			builder.WriteString(grpByAttribValue.(string))
		}
	}
	eventUUID := uuid.NewSHA1(cUUID, []byte(builder.String()))
	return eventUUID, nil
}

func (uh *UsageHandler) makeMetricRecord(eventUiid string, companyID int64, scopeName, metricName, externalCustomerID, metricType, metricTemporality string, dataPoint pmetric.NumberDataPoint, resourceAttributes map[string]any) *entities.MetricRecord {
	metricRecord := &entities.MetricRecord{CompanyID: &companyID, EventID: &eventUiid,
		Time: dataPoint.StartTimestamp().AsTime(), ExternalCustomerID: &externalCustomerID,
		MeterGroup: &scopeName, MeterKey: &metricName}
	attributes := make(map[string]interface{})
	paliqGroupByAttribs := dataPoint.Attributes().AsRaw()[paliqGroupByAttribsKey]
	grpByAttribs := strings.Split(paliqGroupByAttribs.(string), ",")
	sort.Strings(grpByAttribs)
	for _, grpByAttrib := range grpByAttribs {
		attributes[grpByAttrib] = resourceAttributes[grpByAttrib]
	}
	attributes[metricTemporalityKey] = metricTemporality
	attributes[metricTypeAttributeKey] = metricType
	switch dataPoint.ValueType() {
	case pmetric.NumberDataPointValueTypeDouble:
		if dataPoint.DoubleValue() == float64(0) {
			return nil
		}
		attributes[metricValueKey] = dataPoint.DoubleValue()
	case pmetric.NumberDataPointValueTypeInt:
		if dataPoint.IntValue() == int64(0) {
			return nil
		}
		attributes[metricValueKey] = dataPoint.IntValue()
	default:
		return nil
	}
	metricRecord.Attributes = attributes
	return metricRecord
}
