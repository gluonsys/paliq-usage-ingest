package usage_aggregation_scheduler

import (
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"time"
)

// Locks this company ID / Metric Group Combination for a certain number minutes.
func (a *AggregationScheduler) getNextTimeWindow(companyID int64, meterGroup string) (time.Time, time.Time) {
	now := time.Now()
	endAt := now
	key := job_control.GetMetricsAggregatorSchedulerJobKey(companyID, meterGroup)
	beginAt := time.Unix(now.Unix(), 0)
	beginAt = beginAt.Add(-time.Duration(6*30*24) * time.Hour)
	job, err := a.jcClient.ReadJob(key)
	if err != nil {
		log.Errorf(" when trying to get next time window %v", key)
	}
	if job == nil {
		job = &entities.TypedJob{CompanyID: companyID, TypedJobID: key.TypedJobID,
			CreatedAt: endAt.Unix(), UpdatedAt: endAt.Unix(),
			BeginAt: &beginAt, EndAt: &endAt,
		}
		a.jcClient.AddJob(*job)
	}

	if job.BeginAt != nil {
		beginAt = *job.BeginAt
	}
	if job.EndAt != nil {
		endAt = *job.EndAt
	}

	log.Infof(" Getting Aggregate Window for company:%d, meter:%s,  start:%v, end:%v", companyID, meterGroup, beginAt, endAt)
	return beginAt, endAt
}

func (a *AggregationScheduler) updateTimeWindow(companyID int64, meterGroup string, beginAt, endAt time.Time) {
	now := time.Now().Unix()
	zeroTime := time.Unix(0, 0)
	if beginAt.Before(zeroTime.Add(time.Duration(24) * time.Hour)) {
		beginAt = endAt.Add(-time.Duration(a.windowWidthHrs) * time.Hour)
	}
	key := job_control.GetMetricsAggregatorSchedulerJobKey(companyID, meterGroup)
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldBeginAt), expression.Value(beginAt))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldEndAT), expression.Value(endAt))
	a.jcClient.UpdateJob(key, updateExpr, nil)
}
