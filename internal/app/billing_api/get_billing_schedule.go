package billing_api

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
)

func (bh *BillingHandler) getBillingSchedule(writer http.ResponseWriter, request *http.Request) {
	log.Infof("getBillingSchedule called.. %v", request.Context())
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" getBillingSchedule: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	planIDParamValue := chi.URLParam(request, planIDParam)
	if strings.TrimSpace(planIDParamValue) == "" {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	planID, err := uuid.Parse(planIDParamValue)
	if err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	planData, err := bh.db.GetAccountPlan(request.Context(),
		dal.GetAccountPlanParams{
			CompanyID: companyID,
			Uid:       uuid.NullUUID{UUID: planID, Valid: true},
		})
	if err != nil && !strings.Contains(err.Error(), utils.NoRowsInResultSet) {
		log.Errorf("getBillingSchedule:GetAccountPlan: companyID :%d,   planID:%s, %v", companyID, planID.String(), err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	billingSchedule, err := bh.db.GetCustomerBillingScheduleByCompanyCustomerAccountPlan(
		request.Context(),
		dal.GetCustomerBillingScheduleByCompanyCustomerAccountPlanParams{
			CompanyID:      companyID,
			CustomerPlanID: planID,
		})

	if err != nil && !strings.Contains(err.Error(), utils.NoRowsInResultSet) {
		log.Errorf("getBillingSchedule:GetAccountPlan: companyID :%d,   planID:%s, %v", companyID, planID.String(), err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	apiResponse := entities.ApiResponse{}
	billingScheduleResponse := entities.GetBillingScheduleResponse{}
	billingScheduleResponse.BillingScheduleStatus = planData.BillingScheduleStatus
	billingScheduleResponse.BillingSchedule = billingSchedule
	apiResponse.Result = billingScheduleResponse

	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}
