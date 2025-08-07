package apigw_authorizer

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go/aws"
	log "github.com/sirupsen/logrus"
	"net/url"
)

func getIamPoliciesByRoles(ctx context.Context, env string, iamC *iam.Client) (map[string]events.APIGatewayCustomAuthorizerPolicy, error) {
	rv := make(map[string]events.APIGatewayCustomAuthorizerPolicy)
	readOnlyRole := env + "-" + applicationUserReadOnlySuffix
	writeAuthorizedRole := env + "-" + applicationUserWriteAuthorizedSuffix
	adminRole := env + "-" + adminUserAdminOnlySuffix

	readOnlyPolicy, err := getRolePolicy(ctx, readOnlyRole, iamC)
	if err != nil {
		return nil, err
	}
	writeAuthorizedPolicy, err := getRolePolicy(ctx, writeAuthorizedRole, iamC)
	if err != nil {
		return nil, err
	}

	adminAuthorizedPolicy, err := getRolePolicy(ctx, adminRole, iamC)
	if err != nil {
		return nil, err
	}

	rv[readOnlyRole] = *readOnlyPolicy
	rv[writeAuthorizedRole] = *writeAuthorizedPolicy
	rv[adminRole] = *adminAuthorizedPolicy
	rv[none] = blockingPolicyDocument
	log.Infof("Policies Map: %v", rv)
	return rv, nil
}

func getRolePolicy(ctx context.Context, role string, iamC *iam.Client) (*events.APIGatewayCustomAuthorizerPolicy, error) {
	listPoliciesInput := iam.ListAttachedRolePoliciesInput{
		RoleName: aws.String(role),
	}
	policies, err := iamC.ListAttachedRolePolicies(ctx, &listPoliciesInput)
	if err != nil {
		log.Errorf("ListAttachedRolePolicies:%v", err)
		return &blockingPolicyDocument, fmt.Errorf(" could not list polices for role: %s", role)
	}
	policyArn := policies.AttachedPolicies[0].PolicyArn
	getPolicyInput := iam.GetPolicyInput{
		PolicyArn: policyArn,
	}
	policy, err := iamC.GetPolicy(ctx, &getPolicyInput)
	if err != nil {
		log.Errorf("GetPolicy:%v", err)
		return &blockingPolicyDocument, fmt.Errorf(" could not get policy for arn: %s", *policyArn)
	}
	policyVersionInput := iam.GetPolicyVersionInput{
		PolicyArn: policyArn,
		VersionId: policy.Policy.DefaultVersionId,
	}
	versionedPolicy, err := iamC.GetPolicyVersion(ctx, &policyVersionInput)

	if err != nil {
		log.Errorf("GetPolicyVersion:%v", err)
		return &blockingPolicyDocument, fmt.Errorf(" could not get versioned policy for arn: %s and version:%s", *policyArn, *policyVersionInput.VersionId)
	}
	var policyDoc events.APIGatewayCustomAuthorizerPolicy
	urlDecodedPolicyDoc, err := url.QueryUnescape(*versionedPolicy.PolicyVersion.Document)
	if err != nil {
		log.Errorf("QueryUnescape: %s , %v", *versionedPolicy.PolicyVersion.Document, err)
		return &blockingPolicyDocument, fmt.Errorf(" could not get versioned policy for arn: %s and version:%s", *policyArn, *policyVersionInput.VersionId)
	}
	err = json.Unmarshal([]byte(urlDecodedPolicyDoc), &policyDoc)
	if err != nil {
		log.Errorf(" couldn't unmarhsal %s policy :%s, %v ", role, urlDecodedPolicyDoc, err)
		return nil, err
	}
	return &policyDoc, nil
}
