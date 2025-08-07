package apigw_authorizer

import (
	"context"
	"encoding/json"
	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
	"strings"
	"time"
)

const (
	none                                 = "none"
	applicationUserWriteAuthorizedSuffix = "application-user-write-authorized"
	applicationUserReadOnlySuffix        = "application-user-read-only"
	adminUserAdminOnlySuffix             = "admin-only"
	keyDoesNotExist                      = "no rows in result set"
)

func (auth *Authorizer) buildPolicyFromClaims(claims jwt.MapClaims) events.APIGatewayCustomAuthorizerPolicy {
	var userRole string
	preferredRole, found := claims[preferredRoleKey]
	if !found {
		roles, found := claims[rolesKey]
		if !found {
			userRole = none
		} else {
			userRole = strings.Split(roles.([]string)[0], "/")[1]
		}
	} else {
		userRole = strings.Split(preferredRole.(string), "/")[1]
	}
	return auth.roleToPolicyMap[userRole]
}

func (auth *Authorizer) buildPolicyFromApiKey(apiKey string) (events.APIGatewayCustomAuthorizerPolicy, int64, string, string, string) {
	ctx := context.Background()
	now := time.Now()
	keyHash, err := utils.HashPassword(apiKey, auth.hashSalt)
	log.Infof("RemoveMe: keyHash: %s", keyHash)
	if err != nil {
		if !strings.Contains(err.Error(), keyDoesNotExist) {
			log.Errorf(" buildPolicyFromApiKey: %v", err)
		}
		return auth.roleToPolicyMap[none], -1, "", "", ""
	}
	//TODO This should be cached otherwise it will kill the application backend.!!!!!
	keyDB, err := auth.db.GetAPIKeyDetail(ctx, []byte(keyHash))
	if err != nil {
		log.Errorf(" buildPolicyFromApiKey: %v", err)
		return auth.roleToPolicyMap[none], -1, keyHash, "", ""
	} else {
		log.Infof("RemoveMe: keyHash: %s, keyDB: %v", keyHash, keyDB)
	}

	if keyDB.ExpiresOn.Before(now) {
		return auth.roleToPolicyMap[none], keyDB.CompanyID, keyHash, keyDB.Name, keyDB.Uid.UUID.String()
	}
	var iamPolicy entities.PolicyDocumentData
	err = json.Unmarshal(keyDB.IamPolicy.Bytes, &iamPolicy)
	if err != nil {
		log.Errorf(" buildPolicyFromApiKey: %v", err)
		return auth.roleToPolicyMap[none], -1, keyHash, keyDB.Name, keyDB.Uid.UUID.String()
	}
	for _, policyName := range iamPolicy.PolicyNames {
		if strings.Contains(policyName, applicationUserWriteAuthorizedSuffix) {
			return auth.roleToPolicyMap[auth.env+"-"+applicationUserWriteAuthorizedSuffix], keyDB.CompanyID, keyHash, keyDB.Name, keyDB.Uid.UUID.String()
		} else if strings.Contains(policyName, applicationUserReadOnlySuffix) {
			return auth.roleToPolicyMap[auth.env+"-"+applicationUserReadOnlySuffix], keyDB.CompanyID, keyHash, keyDB.Name, keyDB.Uid.UUID.String()
		}
	}
	return auth.roleToPolicyMap[none], keyDB.CompanyID, keyHash, keyDB.Name, keyDB.Uid.UUID.String()
}
