package external_communicator

import (
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/job_control"
	"time"
)

const (
	lockTimeoutSeconds = 60 * 60 * 24 * 30 // 1 month
)

// Locks this company ID / Metric Group Combination for a certain number minutes.
func (ec *ExternalCommunicator) canProceed(companyID int64, jobID string, ownerID *string) bool {
	log.Infof(" Checking to canProceed %d, %s", companyID, jobID)
	now := time.Now().Unix()
	owner := uuid.New().String()
	*ownerID = owner
	jobCompositeKey := job_control.GetExternalCommunicatorJobKey(companyID, jobID)
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldExpiresAt), expression.Value(now+lockTimeoutSeconds))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldOwner), expression.Value(owner))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusActive))
	condJobNotExistsExpr := expression.AttributeNotExists(expression.Name(job_control.DynamoFieldCID)).
		And(expression.AttributeNotExists(expression.Name(job_control.DynamoFieldJobID)))
	err := ec.jcClient.UpdateJob(jobCompositeKey, updateExpr, &condJobNotExistsExpr)
	if err != nil {
		log.Errorf(" while checking if can proceed..  %d, %s,  %v", companyID, jobID, err)
		return false
	}
	return true
}

func (ec *ExternalCommunicator) release(companyID int64, jobID string, owner string) {
	log.Infof("Releasing lock on  %d, %s", companyID, jobID)
	now := time.Now().Unix()
	jobCompositeKey := job_control.GetExternalCommunicatorJobKey(companyID, jobID)
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldExpiresAt), expression.Value(now+900))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldOwner), expression.Value(owner))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusDone))
	condJobStatusExpr := expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusActive))
	condOwnerExpr := expression.Name(job_control.DynamoFieldOwner).Equal(expression.Value(owner))
	condExpr := condJobStatusExpr.And(condOwnerExpr)
	err := ec.jcClient.UpdateJob(jobCompositeKey, updateExpr, &condExpr)
	if err != nil {
		log.Errorf(" releasing lock owner: %s  task: %v,   err: %v", owner, jobCompositeKey, err)
	}
}
