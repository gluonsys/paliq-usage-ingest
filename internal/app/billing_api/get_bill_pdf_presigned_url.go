package billing_api

import (
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

const (
	BillLocationPrefixFormat = "%d/%s"
)

func (bh *BillingHandler) getBillPdfPreSignedUrl(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	log.Infof("getBillPdfPreSignedUrl called.. %v", request.Context())
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" getBillPdfPreSignedUrl: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	billIDParamValue := chi.URLParam(request, billIdParam)
	if strings.TrimSpace(billIDParamValue) == "" {
		log.Errorf(" getBillPdfPreSignedUrl: couldnt get billIDParam from request..%v", err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	billUID, err := uuid.Parse(billIDParamValue)
	if err != nil {
		log.Errorf(" getBillPdfPreSignedUrl: couldnt build billID UUID from request..%v", err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	billRow, err := bh.db.GetCustomerBill(ctx,
		dal.GetCustomerBillParams{
			CompanyID: companyID,
			Uid:       uuid.NullUUID{UUID: billUID, Valid: true},
		},
	)

	if err != nil {
		log.Errorf(" getBillPdfPreSignedUrl: couldnt get the bill for %d %s  ..%v", companyID, billIDParamValue, err)
		writer.WriteHeader(http.StatusNotFound)
		return
	}

	if !billRow.BillPdf.Valid {
		log.Errorf(" getBillPdfPreSignedUrl: couldnt get a valid billpdf url for %d %s  ..%v", companyID, billIDParamValue, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	presSignedURL, err := bh.s3Client.GeneratePreSignedGetURL(bh.billPdfBucket, billRow.BillPdf.String, utils.S3PreSignedURLExpiresInMinutes*time.Minute)

	if err != nil {
		log.Errorf(" getBillPdfPreSignedUrl: couldnt generate a presigned billpdf url for %d %s  ..%v", companyID, billIDParamValue, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	billPDFFileS3URLResponse := entities.BillPDFFileS3URLResponse{}

	billPDFFileS3URLResponse.URL = presSignedURL

	apiResponse := entities.ApiResponse{}
	apiResponse.Result = billPDFFileS3URLResponse
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}

// GetBillLocationPrefix TODO Move this to a utils and use from there in bill creation as well.
func GetBillLocationPrefix(companyID int64, accountUID string) string {
	return fmt.Sprintf(BillLocationPrefixFormat, companyID, accountUID)
}

func formatDate(timeStamp time.Time) string {
	//Define layout for formatting timestamp to string
	return timeStamp.Format("01-02-2006")
}
