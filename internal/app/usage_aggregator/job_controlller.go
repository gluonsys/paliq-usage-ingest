package usage_aggregator

import (
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/utils"
	"time"
)

const (
	lockTimeoutSeconds = 900
)

// Locks this company ID / Metric Group Combination for a certain number minutes.
func (a *Aggregator) canProceed(message entities.AggregationScheduleSQSMessage, ownerID *string) bool {
	log.Infof(" Checking to canProceed %v", message)
	now := time.Now().Unix()
	owner := uuid.New().String()
	*ownerID = owner
	jobCompositeKey := job_control.GetMetricsAggregatorJobKey(message.CompanyID, message.MeterGroup)
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldExpiresAt), expression.Value(now+lockTimeoutSeconds))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldOwner), expression.Value(owner))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusActive))
	condJobStatusExpr := expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusDone))
	condJobNotExistsExpr := expression.AttributeNotExists(expression.Name(job_control.DynamoFieldCID)).
		And(expression.AttributeNotExists(expression.Name(job_control.DynamoFieldJobID)))
	condExpr := condJobNotExistsExpr.Or(condJobStatusExpr)
	err := a.jcClient.UpdateJob(jobCompositeKey, updateExpr, &condExpr)
	if err != nil {
		log.Errorf(" while checking if can proceed.. %v ,   %v", message, err)
		return false
	}
	return true
}

func (a *Aggregator) release(owner string, message entities.AggregationScheduleSQSMessage) {
	log.Infof("Releasing lock on %v", message)
	now := time.Now().Unix()
	jobCompositeKey := job_control.GetMetricsAggregatorJobKey(message.CompanyID, message.MeterGroup)
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldExpiresAt), expression.Value(now+900))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldOwner), expression.Value(owner))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusDone))
	condJobStatusExpr := expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusActive))
	condOwnerExpr := expression.Name(job_control.DynamoFieldOwner).Equal(expression.Value(owner))
	condExpr := condJobStatusExpr.And(condOwnerExpr)
	err := a.jcClient.UpdateJob(jobCompositeKey, updateExpr, &condExpr)
	if err != nil {
		log.Errorf(" releasing lock owner: %s  task: %v,   err: %v", owner, message, err)
	}
}

func (a *Aggregator) updateAggregateTimeWindow(companyID int64, meterGroup string, beginAt, endAt time.Time) {
	now := time.Now()
	monthBeginAt := utils.RoundDownToMonthStart(time.Now(), 1, utils.DefaultTimeZone)
	beginAt = beginAt.Add(-time.Duration(2*30*24) * time.Hour)
	if beginAt.Before(monthBeginAt) {
		beginAt = monthBeginAt
	} else {
		beginAt = endAt.Add(-time.Duration(a.windowWidthHrs) * time.Hour)
	}
	log.Infof(" Setting Aggregate Window for company:%d, meter:%s,  start:%v, end:%v", companyID, meterGroup, beginAt, endAt)
	if endAt.Add(-time.Duration(15) * time.Minute).Before(now) {
		endAt = now
	}
	key := job_control.GetMetricsAggregatorSchedulerJobKey(companyID, meterGroup)
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldBeginAt), expression.Value(beginAt))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldEndAT), expression.Value(endAt))
	a.jcClient.UpdateJob(key, updateExpr, nil)
}
