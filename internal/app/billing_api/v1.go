package billing_api

import (
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
)

const (
	v1BillingContext          = "/v1/billing"
	v1PlanComparisonsContext  = "/v1/plan_comparisons"
	billingScheduleCreated    = "created"
	billingScheduleExpired    = "expired"
	billingScheduleNone       = "none"
	billingScheduleTerminated = "terminated"
)

func (bh *BillingHandler) getV1BillingRouter() *chi.Mux {
	v1BillingRouter := chi.NewRouter()
	v1BillingRouter.Get(getSummaryBills, bh.getSummaryBills)
	v1BillingRouter.Get(getBillDetails, bh.getBillDetail)
	v1BillingRouter.Put(approveBill, bh.approveBill)
	v1BillingRouter.Get(getLatestBill, bh.getToDateUnBilledPerPlan)
	v1BillingRouter.Put(setBillingSchedule, bh.setBillingSchedule)
	v1BillingRouter.Put(setBillingScheduleInternal, bh.setBillingSchedule)
	v1BillingRouter.Get(getBillingSchedule, bh.getBillingSchedule)
	v1BillingRouter.Put(terminatePlan, bh.terminatePlan)
	v1BillingRouter.Get(getBillPdfPreSignedUrl, bh.getBillPdfPreSignedUrl)
	return v1BillingRouter
}
func (bh *BillingHandler) getV1PaymentRouter() *chi.Mux {
	v1BillingRouter := chi.NewRouter()
	v1BillingRouter.Put(setupPaymentWebhook, bh.setupPaymentWebhook)
	return v1BillingRouter
}
func (bh *BillingHandler) getV1PlanComparisonsRouter() *chi.Mux {
	v1PlanComparisonsRouter := chi.NewRouter()
	v1PlanComparisonsRouter.Post(showCustomersAndPlansComparisons, bh.showCustomersAndPlansComparisons)
	return v1PlanComparisonsRouter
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
