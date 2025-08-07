package usage_api

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/awslabs/aws-lambda-go-api-proxy/core"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"strings"
)

const (
	v1UsageContext        = "/v1/usage"
	contentTypeHeader     = "content-type"
	contentEncodingHeader = "content-encoding"
	protoBufContentType   = "application/x-protobuf"
	contentZipEncoding    = "gzip"
)

func isRequestValid(metricsRequest entities.PutMetricsRequest) bool {
	if len(metricsRequest.Metrics) < 1 {
		return false
	}
	for _, metricRecord := range metricsRequest.Metrics {
		log.Infof("checking..")
		if (metricRecord.MeterGroup == nil && metricRecord.MeterKey == nil) ||
			metricRecord.EventID == nil ||
			metricRecord.ExternalCustomerID == nil ||
			strings.TrimSpace(*metricRecord.ExternalCustomerID) == "" {
			return false
		}
	}
	log.Infof("checked....")
	return true
}

// Adds a set of Usage data.
func (uh *UsageHandler) v1Add(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" getMonthlyConsumption: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	uuID := uuid.New()
	metricsRequest := entities.PutMetricsRequest{JobID: uuID.String(), RequestType: utils.MetricsLoadRequestTypeRest}
	d := json.NewDecoder(request.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&metricsRequest); err != nil {
		log.Errorf("Incorrect metrics format %s", err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	if companyID == 5 {
		jR, _ := json.Marshal(metricsRequest)
		log.Infof("kwanzoo ingest request: %v", string(jR))
	}
	log.Infof("starting validation")
	if !isRequestValid(metricsRequest) {
		log.Error("Missing Fields..")
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	for _, metricRecord := range metricsRequest.Metrics {
		log.Debugf("v1Add : companyID-before %d", companyID)
		metricRecord.CompanyID = &companyID
		log.Debugf("v1Add : companyID-after %d", metricRecord.CompanyID)
	}

	log.Infof("putting in kinesis..")
	// We are assuming all the records are from the same client, and therefore have the
	// same company_id. We use the company id as the partition key for kinesis for now.
	if len(metricsRequest.Metrics) > 0 {
		record, _ := json.Marshal(metricsRequest)
		log.Debugf("v1Add: record: %s", string(record))
		err := uh.KinesisClient.PutRecord(ctx, string(record), strconv.FormatInt(companyID, 10))
		if err != nil {
			log.Error("Error inserting to the Kinesis Stream..", err)
		}
	}
	log.Infof("put in kinesis..")

	writer.WriteHeader(http.StatusAccepted)
}

// Generates a signed url to upload a file to S3.
func (uh *UsageHandler) v1GetGeneratedSignedS3URLForMetricsUpload(writer http.ResponseWriter, request *http.Request) {
	uh.v1GetGeneratedSignedS3URL(writer, request, job_control.GetMetricsFileIngesterJobKey, uh.metricsIngestionBucket, metricsUploadsAllowedFileTypes)
}

func (uh *UsageHandler) v1GetGeneratedSignedS3URLForCustomersUpload(writer http.ResponseWriter, request *http.Request) {
	uh.v1GetGeneratedSignedS3URL(writer, request, job_control.GetCustomersFileIngesterJobKey, uh.customersIngestionBucket, customerUploadsAllowedFileTypes)
}

func (uh *UsageHandler) getV1UsageRouter() *chi.Mux {
	v1UsageMetricsRouter := chi.NewRouter()
	v1UsageMetricsRouter.Get(generateSignedS3URLEndpointForMetricsUpload, uh.v1GetGeneratedSignedS3URLForMetricsUpload)
	v1UsageMetricsRouter.Post(postMetricsEndpoint, uh.v1Add)
	v1UsageMetricsRouter.Get(generateSignedS3URLEndpointForCustomerUpload, uh.v1GetGeneratedSignedS3URLForCustomersUpload)
	v1UsageMetricsRouter.Get(getUploadJobStatuses, uh.getJobStatuses)
	v1UsageMetricsRouter.Get(getAllCustomersMonthlyServiceUsageCostSummaryEndpoint, uh.v1GetAllCustomersMonthlyServiceUsageCostSummary)
	v1UsageMetricsRouter.Get(getCustomersMonthlyServiceUsageCostDetailEndpoint, uh.v1GetCustomerServiceUsageCostDetail)
	v1UsageMetricsRouter.Get(getEventsEndpoint, uh.getEvents)
	return v1UsageMetricsRouter
}

func getUserIDCompanyIDFromContext(ctx context.Context) (string, int64, error) {
	gatewayContext, found := core.GetAPIGatewayContextFromContext(ctx)
	if !found {
		log.Error("gatewayContext missing..")
		return "", -1, errors.New("bad request")
	}
	userID := gatewayContext.Authorizer[utils.UserIdContextKey].(string)
	companyIDString := gatewayContext.Authorizer[utils.CompanyIdContextKey].(string)
	if userID == "" || companyIDString == "" {
		log.Errorf("Both userID and companyID need to be present in the request, userID is %s , and companyID is %s", userID, companyIDString)
		return "", -1, errors.New("bad request")
	}
	companyID, err := strconv.ParseInt(companyIDString, 10, 64)
	return userID, companyID, err
}
func getPageSizeAndNumber(request http.Request) (int, int) {
	var pageSize, pageNumber int
	var err error
	pageSizeString := request.URL.Query().Get(pageSizeParam)
	pageNumberString := request.URL.Query().Get(pageNumberParam)
	if pageSizeString != "" {
		pageSize, err = strconv.Atoi(pageSizeString)
		if err != nil {
			pageSize = defaultPageSize
		}
	} else {
		pageSize = defaultPageSize
	}
	if pageNumberString != "" {
		pageNumber, err = strconv.Atoi(pageNumberString)
		if err != nil {
			pageNumber = defaultPageNumber
		}
	} else {
		pageNumber = defaultPageNumber
	}

	return pageSize, pageNumber
}
