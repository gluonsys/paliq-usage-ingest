package billing_api

import (
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

func (bh *BillingHandler) terminatePlan(writer http.ResponseWriter, request *http.Request) {
	log.Infof("terminatePlan called.. %v", request.Context())
	now := time.Now()
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" terminatePlan: couldnt get companyID from session..%v", err)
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

	billingSchedule, err := bh.db.GetCustomerBillingScheduleByCompanyCustomerAccountPlan(
		request.Context(),
		dal.GetCustomerBillingScheduleByCompanyCustomerAccountPlanParams{
			CompanyID:      companyID,
			CustomerPlanID: planID,
		})

	if err != nil && !strings.Contains(err.Error(), utils.NoRowsInResultSet) {
		log.Errorf("terminatePlan:GetCustomerBillingScheduleByCompanyCustomerAccountPlan: companyID :%d,   planID:%s, %v", companyID, planID.String(), err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	var billingScheduleItemsToDelete []string

	for _, billingScheduleItem := range billingSchedule {
		if billingScheduleItem.BillingStartDate.After(now) {
			billingScheduleItemsToDelete = append(billingScheduleItemsToDelete, billingScheduleItem.Uid.UUID.String())
		}
	}
	tx, err := bh.pgxConn.Begin(request.Context())
	if err != nil {
		log.Errorf("terminatePlan:GetCustomerBillingScheduleByCompanyCustomerAccountPlan: companyID :%d,   planID:%s, %v", companyID, planID.String(), err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	tx, err = bh.pgxConn.Begin(request.Context())
	log.Infof("updateUsage: Got transaction")
	if err != nil {
		log.Errorf(" couldn't create transaction: %v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(request.Context())
	qtx := bh.db.WithTx(tx)
	err = qtx.DeleteBillingScheduleItems(request.Context(),
		dal.DeleteBillingScheduleItemsParams{
			CompanyID: companyID,
			Column2:   billingScheduleItemsToDelete,
		})

	err = qtx.UpdateAccountPlanBillingScheduleStatus(request.Context(),
		dal.UpdateAccountPlanBillingScheduleStatusParams{
			CompanyID: companyID,
			Uid: uuid.NullUUID{
				Valid: true,
				UUID:  planID,
			},
			BillingScheduleStatus: billingScheduleTerminated,
		})

	err = tx.Commit(request.Context())
	if err != nil {
		log.Errorf("terminatePlan: delete schedule items and update status. companyID :%d,  planID:%s, %v", companyID, planID.String(), err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	writer.WriteHeader(http.StatusOK)
}
