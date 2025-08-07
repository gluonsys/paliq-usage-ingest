package usage_api

import (
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/utils"
	"path/filepath"
	"strings"
	"time"
)

var (
	customerUploadsAllowedFileTypes = map[string]bool{utils.FileTypeExtCsv: true}
	metricsUploadsAllowedFileTypes  = map[string]bool{utils.FileTypeExtJson: true, utils.FileTypeExtCsv: true}
)

func (uh *UsageHandler) v1GetGeneratedSignedS3URL(writer http.ResponseWriter, request *http.Request, keyMaker func(int64, string) job_control.TypedJobCompositeKey, bucket string, allowedFileTypes map[string]bool) {
	jobID := uuid.New().String()
	userID, companyID, err := getUserIDCompanyIDFromContext(request.Context())
	now := time.Now().Unix()
	if err != nil {
		log.Error("Error getting user id  or company id from the request..")
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	fileName := chi.URLParam(request, fileNameParam)
	log.Debugf("got fileName param %s", fileName)
	if strings.TrimSpace(fileName) == "" {
		log.Errorf("Missing File name for Company: %d  , User: %s", companyID, userID)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	fileTypeExt := filepath.Ext(fileName)
	log.Debugf("Got fileTypeExt %s", fileTypeExt)
	if !allowedFileTypes[fileTypeExt] {
		log.Errorf("invalid File type %s for Company: %d  , User: %s , bucket: %s", fileTypeExt, companyID, userID, bucket)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	key := fmt.Sprintf("%d_%s_%s", companyID, jobID, fileName)

	log.Infof("generating upload url for, bucket: %s, key:%s", bucket, key)
	presSignedURL, headers, err := uh.S3Client.GeneratePreSignedPutURL(bucket, key)
	log.Debugf("Generated  Presigned URL for Company: %d , User: %s, jobID: %s", companyID, userID, jobID)
	if err != nil {
		log.Error("Error getting pre signed url,", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	compositeKey := keyMaker(companyID, jobID)
	job := entities.TypedJob{
		CompanyID:  companyID,
		TypedJobID: compositeKey.TypedJobID,
		Status:     job_control.JobStatusWaitingFileUpload,
		CreatedAt:  now,
		UpdatedAt:  now,
		ExpiresAt:  now + job_control.JobInitialExpiresInMinutes*60, // Set to expire initially in 15 minutes.
		Owner:      fileName,
	}
	err = uh.jcClient.AddJob(job)
	if err != nil {
		log.Errorf("Error creating job record for Company %d,  typed jobID %s via User %s \t %s,", companyID, compositeKey.TypedJobID, userID, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	generateUploadURLResponse := entities.GenerateUploadFileS3URLResponse{JobID: jobID, URL: presSignedURL}
	for header, values := range headers {
		newHeader := entities.Header{
			Header: header,
			Value:  strings.Join(values, ","),
		}
		generateUploadURLResponse.Headers = append(generateUploadURLResponse.Headers, newHeader)
	}
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err = enc.Encode(generateUploadURLResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}
