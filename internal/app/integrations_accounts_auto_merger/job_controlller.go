package integrations_accounts_auto_merger

import (
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"strconv"
	"time"
)

const (
	lockTimeoutSeconds = 900
)

// Locks this company ID / Metric Group Combination for a certain number minutes.
func (f *AccountsAutoMerger) canProceed(message entities.IntegrationsAutoMergeAccountsSQSMessage, ownerID *string) bool {
	log.Infof(" Checking to canProceed %v", message)
	now := time.Now().Unix()
	owner := uuid.New().String()
	*ownerID = owner
	jobID := strconv.FormatInt(message.CompanyID, 10)
	jobCompositeKey := job_control.GetIntegrationAccountsAutoMergerJobKey(message.CompanyID, jobID)
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldExpiresAt), expression.Value(now+lockTimeoutSeconds))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldOwner), expression.Value(owner))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusActive))
	condJobStatusExpr := expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusDone))
	condJobNotExistsExpr := expression.AttributeNotExists(expression.Name(job_control.DynamoFieldCID)).
		And(expression.AttributeNotExists(expression.Name(job_control.DynamoFieldJobID)))
	condExpr := condJobNotExistsExpr.Or(condJobStatusExpr)
	err := f.jcClient.UpdateJob(jobCompositeKey, updateExpr, &condExpr)
	if err != nil {
		log.Errorf(" while checking if can proceed.. %v ,   %v", message, err)
		return false
	}
	return true
}

func (f *AccountsAutoMerger) release(owner string, message entities.IntegrationsAutoMergeAccountsSQSMessage) {
	log.Infof("Owner %s releasing lock on %v", owner, message)
	now := time.Now().Unix()
	jobID := strconv.FormatInt(message.CompanyID, 10)
	jobCompositeKey := job_control.GetIntegrationAccountsAutoMergerJobKey(message.CompanyID, jobID)
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusDone))
	condJobStatusExpr := expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusActive))
	condOwnerExpr := expression.Name(job_control.DynamoFieldOwner).Equal(expression.Value(owner))
	condExpr := condJobStatusExpr.And(condOwnerExpr)
	err := f.jcClient.UpdateJob(jobCompositeKey, updateExpr, &condExpr)
	if err != nil {
		log.Errorf(" releasing lock owner: %s  task: %v,   err: %v", owner, message, err)
	}
}
