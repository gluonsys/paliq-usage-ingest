package usage_api

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"strings"
	"time"
)

func (uh *UsageHandler) getJobStatuses(writer http.ResponseWriter, request *http.Request) {
	userID, companyID, err := getUserIDCompanyIDFromContext(request.Context())
	var uploadJobStatuses []entities.UploadJobStatus
	if err != nil {
		log.Error("Error getting user id  or company id from the request..")
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	jobType := chi.URLParam(request, uploadJobTypeParam)
	log.Debugf("got jobTypeParam param %s", jobType)
	if strings.TrimSpace(jobType) == "" {
		log.Errorf("Missing upload job type for Company: %d  , User: %s", companyID, userID)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	if jobType != jobTypeCustomersUpload && jobType != jobTypeMetricsUpload && jobType != jobTypeAnyUpload {
		log.Errorf("Invalid upload job type for Company: %d  , User: %s, jobType:%s", companyID, userID, jobType)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	jobTypeToStatusInterpreter := make(map[string]func(entities.TypedJob) entities.UploadJobStatus)
	jobTypeToStatusPrefix := make(map[string]string)
	jobTypeToStatusInterpreter[jobTypeCustomersUpload] = customersUploadJobStatusInterpreter
	jobTypeToStatusInterpreter[jobTypeMetricsUpload] = metricsUploadJobStatusInterpreter
	jobTypeToStatusPrefix[jobTypeMetricsUpload] = job_control.MetricsFileIngesterPrefix
	jobTypeToStatusPrefix[jobTypeCustomersUpload] = job_control.CustomerFileIngesterPrefix
	var jobTypesSeeked []string
	if jobType == jobTypeMetricsUpload {
		jobTypesSeeked = append(jobTypesSeeked, jobTypeMetricsUpload)
	} else if jobType == jobTypeCustomersUpload {
		jobTypesSeeked = append(jobTypesSeeked, jobTypeCustomersUpload)
	} else {
		jobTypesSeeked = append(jobTypesSeeked, jobTypeMetricsUpload)
		jobTypesSeeked = append(jobTypesSeeked, jobTypeCustomersUpload)
	}

	for _, jobTypeSeeked := range jobTypesSeeked {
		typedJobs, err := uh.jcClient.GetJobs(companyID, jobTypeToStatusPrefix[jobTypeSeeked])
		if err != nil {
			log.Errorf(" couldn't get job statuses for compnay :%d, type:%s ..%v", companyID, jobTypeSeeked, err)
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
		for _, typedJob := range typedJobs {
			uploadJobStatus := jobTypeToStatusInterpreter[jobTypeSeeked](typedJob)
			uploadJobStatuses = append(uploadJobStatuses, uploadJobStatus)
		}
	}

	response := entities.UploadJobStatuses{
		JobStatuses: uploadJobStatuses,
	}
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = response
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode job statuses response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}

func customersUploadJobStatusInterpreter(job entities.TypedJob) entities.UploadJobStatus {
	jobStatus := entities.UploadJobStatus{
		LastUpdated: time.Unix(job.UpdatedAt, 0),
		StartAt:     job.BeginAt,
		EndAt:       job.EndAt,
		File:        job.Owner,
		JobID:       strings.Split(job.TypedJobID, job_control.Separator)[1],
	}

	switch status := job.Status; status {
	case job_control.JobStatusUnprocessable:
		fallthrough
	case job_control.JobStatusActive:
		fallthrough
	case job_control.JobStatusRetry:
		fallthrough
	case job_control.JobStatusWaitingFileUpload:
		fallthrough
	case job_control.JobStatusDone:
		jobStatus.Status = status
	}
	return jobStatus
}

func metricsUploadJobStatusInterpreter(job entities.TypedJob) entities.UploadJobStatus {
	jobStatus := entities.UploadJobStatus{
		StartAt:     job.BeginAt,
		EndAt:       job.EndAt,
		LastUpdated: time.Unix(job.UpdatedAt, 0),
		File:        job.Owner,
		JobID:       strings.Split(job.TypedJobID, job_control.Separator)[1],
	}

	jobStatus.Status = job.Status
	return jobStatus
}
