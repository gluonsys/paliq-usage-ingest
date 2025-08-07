package utils

import (
	"context"
	"errors"
	"github.com/awslabs/aws-lambda-go-api-proxy/core"
	log "github.com/sirupsen/logrus"
	"net/http"
	"strconv"
	"strings"
)

const (
	pageSizeParam     = "page_size"
	pageNumberParam   = "page_number"
	defaultPageSize   = 10
	defaultPageNumber = 1
)

func GetUserIDCompanyIDFromRequest(request http.Request) (string, int64, error) {
	if strings.Contains(request.URL.Path, "/internal") {
		companyIDString := request.Header.Get(CompanyIdContextKey)
		if strings.TrimSpace(companyIDString) == "" {
			return "", -1, errors.New("bad request")
		}
		companyID, err := strconv.ParseInt(companyIDString, 10, 64)
		return "1", companyID, err
	}
	gatewayContext, found := core.GetAPIGatewayContextFromContext(request.Context())
	if !found {
		log.Error("gatewayContext missing..")
		return "", -1, errors.New("bad request")
	}
	userID := gatewayContext.Authorizer[UserIdContextKey].(string)
	companyIDString := gatewayContext.Authorizer[CompanyIdContextKey].(string)
	if userID == "" || companyIDString == "" {
		log.Errorf("Both userID and companyID need to be present in the request, userID is %s , and companyID is %s", userID, companyIDString)
		return "", -1, errors.New("bad request")
	}
	companyID, err := strconv.ParseInt(companyIDString, 10, 64)
	return userID, companyID, err
}

func GetUserIDCompanyIDAccountIDFromContext(ctx context.Context) (string, int64, string, error) {
	gatewayContext, found := core.GetAPIGatewayContextFromContext(ctx)
	accountID := gatewayContext.AccountID
	if !found {
		log.Error("gatewayContext missing..")
		return "", -1, accountID, errors.New("bad request")
	}
	userID := gatewayContext.Authorizer[UserIdContextKey].(string)
	companyIDString := gatewayContext.Authorizer[CompanyIdContextKey].(string)
	if userID == "" || companyIDString == "" {
		log.Errorf("Both userID and companyID need to be present in the request, userID is %s , and companyID is %s", userID, companyIDString)
		return "", -1, accountID, errors.New("bad request")
	}
	companyID, err := strconv.ParseInt(companyIDString, 10, 64)
	return userID, companyID, accountID, err
}

func GetPageSizeAndNumber(request http.Request) (int, int) {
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
