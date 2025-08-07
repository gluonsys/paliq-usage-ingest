package billing_api

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/billing"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
)

func (bh *BillingHandler) getBillDetail(writer http.ResponseWriter, request *http.Request) {
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" GetCustomerBill: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	billID := chi.URLParam(request, billIdParam)
	log.Debugf("got billID param %s", billID)
	if billID == "" {
		log.Errorf(" GetCustomerBill: couldnt get billId param..%v", err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	billUID, err := uuid.Parse(billID)
	if err != nil {
		log.Errorf(" GetCustomerBill: couldnt parse billId %s , got %v", billID, err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	bill, err := bh.db.GetCustomerBill(request.Context(),
		dal.GetCustomerBillParams{
			CompanyID: companyID,
			Uid:       uuid.NullUUID{UUID: billUID, Valid: true},
		})

	if err != nil {
		log.Errorf(" GetCustomerBill: couldnt get bill for Id %s , got %v", billID, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	companyDB, err := bh.db.GetCompany(request.Context(), companyID)

	if err != nil {
		log.Errorf("GetCustomerBill: GetCompany couldnt retrieve the company: %d, billUID:%v \n %v", companyID, billUID, err)
		return
	}

	billResponse, err := billing.ConvertToBillResponse(bill, companyDB, billID)
	if err != nil {
		log.Errorf("could not convert to billResponse")
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = billResponse
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}

}
