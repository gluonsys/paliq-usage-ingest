package apigw_authorizer

import (
	"context"
	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v4"
	"github.com/lestrrat-go/jwx/v2/jwk"
	log "github.com/sirupsen/logrus"
	"net/http"
	"strings"
)

func (auth *Authorizer) handleJwt(ctx context.Context, event events.APIGatewayV2CustomAuthorizerV2Request) (
	events.APIGatewayV2CustomAuthorizerIAMPolicyResponse, error) {
	log.Debugf("Entering handleJWT..")
	var policyDocument events.APIGatewayCustomAuthorizerPolicy
	bearerToken := event.Headers[authorizationHeader]
	token := strings.TrimPrefix(bearerToken, "Bearer")
	log.Debugf("Token: %s", token)
	appClientID, keys := auth.getAppClientIDAndKeys(event)
	claims, ok := DecodeVerify(token, appClientID, keys)
	log.Debugf("claims: %v, ok: %v", claims, ok)
	principal, context, permitted := getPrincipalAndContext(claims)
	log.Debugf("permitted: %v", permitted)
	if ok && permitted {
		policyDocument = auth.buildPolicyFromClaims(claims)
	} else {
		policyDocument = blockingPolicyDocument
	}
	response := events.APIGatewayV2CustomAuthorizerIAMPolicyResponse{
		PrincipalID:    principal,
		Context:        context,
		PolicyDocument: policyDocument,
	}
	log.Debugf("Response: %v", response)
	return response, nil
}

func getPrincipalAndContext(claims jwt.MapClaims) (string, map[string]interface{}, bool) {
	permitted := false
	sub := ""
	subInterface, found := claims[subKey]
	context := make(map[string]interface{})
	if found {
		sub = subInterface.(string)
		context["sub"] = sub
	}
	userName, found := claims[userNameKey]
	if found {
		context["user_name"] = userName.(string)
	}
	companyID, found := claims[companyIDKey]
	if found {
		context["company_id"] = companyID.(string)
	}
	userID, found := claims[userIDKey]
	if found {
		context["user_id"] = userID.(string)
	}
	companyName, found := claims[companyNameKey]
	if found {
		context["company_name"] = companyName.(string)
	}
	companyUuid, found := claims[companyUuidKey]
	if found {
		context["company_uuid"] = companyUuid.(string)
	}

	tokenUse, found := claims[tokenUseKey]
	if found && tokenUse.(string) == "id" {
		permitted = true
	}
	return sub, context, permitted
}

func (auth *Authorizer) getAppClientIDAndKeys(event events.APIGatewayV2CustomAuthorizerV2Request) (string, jwk.Set) {
	if event.RequestContext.HTTP.Method == http.MethodPost &&
		(strings.Contains(event.RequestContext.HTTP.Path, companiesPathContext) ||
			strings.Contains(event.RequestContext.HTTP.Path, usersPathContext)) {
		return auth.adminAppClientId, auth.adminKeys
	} else {
		return auth.appClientId, auth.userKeys
	}
}
