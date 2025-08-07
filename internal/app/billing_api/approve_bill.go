package billing_api

import (
	"database/sql"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
)

func (bh *BillingHandler) approveBill(writer http.ResponseWriter, request *http.Request) {
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" v1ApproveBill: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	billID := chi.URLParam(request, billIdParam)
	log.Debugf("got billID param %s", billID)
	if billID == "" {
		log.Errorf(" v1ApproveBill: couldnt get billId param..%v", err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	billUID, err := uuid.Parse(billID)
	if err != nil {
		log.Errorf(" v1ApproveBill: couldnt parse billId %s , got %v", billID, err)
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	err = bh.db.UpdateCustomerBillWorkflow(request.Context(), dal.UpdateCustomerBillWorkflowParams{
		Status:    "new",
		CompanyID: companyID,
		Uid: uuid.NullUUID{
			UUID:  billUID,
			Valid: true,
		},
		Status_2:        "approved",
		LastEmailSentAt: sql.NullTime{},
	})
	if err != nil {
		log.Errorf(" v1ApproveBill: couldnt update bill for Id %s , got %v", billID, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = "approved"
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}
