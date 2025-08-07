package apigw_authorizer

import (
	"github.com/aws/aws-lambda-go/events"
	log "github.com/sirupsen/logrus"
	"strconv"
	"strings"
)

const (
	apiKeyLength           = 64
	generateApiKeyRouteKey = "POST /generate-api-key"
)

func (auth *Authorizer) handleApiKey(path, apiKey string) (
	events.APIGatewayV2CustomAuthorizerIAMPolicyResponse, error) {
	if strings.Contains(path, generateApiKeyRouteKey) || !auth.isKeyValid(apiKey) {
		return events.APIGatewayV2CustomAuthorizerIAMPolicyResponse{
			PrincipalID:    "",
			PolicyDocument: blockingPolicyDocument,
			Context:        nil,
		}, nil
	}
	policy, companyID, keyHash, keyName, keyUID := auth.buildPolicyFromApiKey(apiKey)
	context := make(map[string]interface{})
	context["sub"] = keyUID
	context["user_name"] = keyName
	context["company_id"] = strconv.FormatInt(companyID, 10)
	context["user_id"] = "-1"
	log.Infof("RemoveMe: context %v", context)
	return events.APIGatewayV2CustomAuthorizerIAMPolicyResponse{
		PrincipalID:    keyHash,
		PolicyDocument: policy,
		Context:        context,
	}, nil
}

func (auth *Authorizer) isKeyValid(apiKey string) bool {
	if len(apiKey) != apiKeyLength {
		return false
	}
	return true
}
