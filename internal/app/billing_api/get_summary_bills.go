package billing_api

import (
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"time"
)

const AllCustomers = "ALL"

func (bh *BillingHandler) getSummaryBills(writer http.ResponseWriter, request *http.Request) {
	_, companyID, err := utils.GetUserIDCompanyIDFromRequest(*request)
	if err != nil {
		log.Errorf(" v1GetCustomerServiceUsageCostDetail: couldnt get companyID from session..%v", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	externalCustomerID := request.URL.Query().Get(customerIdParam)
	log.Debugf("got externalCustomerID param %s", externalCustomerID)
	var fromDate, toDate time.Time
	now := time.Now()
	from := chi.URLParam(request, utils.FromParam)
	if from == "" {
		from = "2"
	}
	monthsBack, err := strconv.Atoi(from)
	if err != nil { // try date rfc 33369
		fromDate, err = time.Parse(time.RFC3339, from)
		if err != nil { // Neither months back, nor proper date
			fromDate = utils.RoundDownToMonthStart(now, 2, utils.DefaultTimeZone)
		}
	} else {
		fromDate = utils.RoundDownToMonthStart(now, monthsBack, utils.DefaultTimeZone)
	}
	to := chi.URLParam(request, utils.ToParam)
	if to == "" {
		to = "1"
	}
	//monthsTo, err := strconv.Atoi(to)
	if err != nil { // try date rfc 33369
		toDate, err = time.Parse(time.RFC3339, to)
		if err != nil { // Neither months back, nor proper date
			toDate = now
		}
	} else {
		toDate = now
	}

	pageSize, pageNumber := getPageSizeAndNumber(*request)

	if externalCustomerID == "" {
		externalCustomerID = AllCustomers
	}
	var summaryBills []*entities.BillSummaryRestResponseEntity

	if externalCustomerID == AllCustomers {
		summaryBills, err = bh.getAllCustomersSummaries(request.Context(), companyID, fromDate, toDate)
	} else {
		summaryBills, err = bh.getCustomerSummaries(request.Context(), companyID, externalCustomerID, fromDate, toDate)
	}

	if err != nil {
		log.Errorf(" while getting summari bills  for company:%d,From:%v,To:%v, err: %v", companyID, fromDate, toDate, err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	log.Infof("StartDate: %v, ToDate:%v, bills:%v,   Length:%d", fromDate, toDate, summaryBills, len(summaryBills))

	pageStartAt, pageEndAt, pagination := utils.BuildPagination(pageNumber, pageSize,
		len(summaryBills), v1BillingContext, fmt.Sprintf("/get-summary-bills/%s/%s?customer_id=%s", from, to, externalCustomerID))
	apiResponse := entities.ApiResponse{}
	apiResponse.Result = summaryBills[pageStartAt:pageEndAt]
	apiResponse.Pagination = &pagination
	enc := json.NewEncoder(writer)
	enc.SetEscapeHTML(false)
	err = enc.Encode(apiResponse)
	if err != nil {
		log.Errorf("could not encode response")
		writer.WriteHeader(http.StatusInternalServerError)
	}
}
