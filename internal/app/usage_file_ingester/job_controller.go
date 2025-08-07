package usage_file_ingester

import (
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"strings"
	"time"
)

func (f *FileIngester) setJobRetry(job *entities.TypedJob) error {
	log.Infof("setJobRetry: %d,   %s", job.CompanyID, job.TypedJobID)
	now := time.Now().Unix()
	key := job_control.TypedJobCompositeKey{CompanyID: job.CompanyID, TypedJobID: job.TypedJobID}
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatusDetail), expression.Value(job.DetailedStatus))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusRetry))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldExpiresAt), expression.Value(now+job_control.JobFinalExpiresInDays*24*60*60))
	condJobStatusExpr := expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusActive))
	return f.jcClient.UpdateJob(key, updateExpr, &condJobStatusExpr)
}

func (f *FileIngester) updateProcessChunkJobStatus(job *entities.TypedJob, doneChunks string, statusRetry bool) error {
	now := time.Now().Unix()
	key := job_control.TypedJobCompositeKey{CompanyID: job.CompanyID, TypedJobID: job.TypedJobID}
	job.DetailedStatus.LocationMap[job_control.LocationS3Ingest][job_control.LocationS3IngestChunksDone] =
		mergeCommaSeparatedStrings(doneChunks, job.DetailedStatus.LocationMap[job_control.LocationS3Ingest][job_control.LocationS3IngestChunksDone])
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatusDetail), expression.Value(job.DetailedStatus))
	if statusRetry {
		updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusRetry))
	}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	condJobStatusExpr := expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusActive))
	return f.jcClient.UpdateJob(key, updateExpr, &condJobStatusExpr)
}

func (f *FileIngester) setJobDone(job *entities.TypedJob) error {
	log.Infof("setJobDone: %d,   %s   ", job.CompanyID, job.TypedJobID)
	key := job_control.TypedJobCompositeKey{CompanyID: job.CompanyID, TypedJobID: job.TypedJobID}
	now := time.Now().Unix()
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatusDetail), expression.Value(job.DetailedStatus))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusDone))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	return f.jcClient.UpdateJob(key, updateExpr, nil)
}

func (f *FileIngester) setJobUnprocessable(job *entities.TypedJob) error {
	log.Infof("setJobUnprocessable: %d,   %s   %s", job.CompanyID, job.TypedJobID)
	now := time.Now().Unix()
	key := job_control.TypedJobCompositeKey{CompanyID: job.CompanyID, TypedJobID: job.TypedJobID}
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusUnprocessable))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	return f.jcClient.UpdateJob(key, updateExpr, nil)
}

func (f *FileIngester) pickupJob(key job_control.TypedJobCompositeKey) (*entities.TypedJob, error) {
	log.Infof("pickupJob: %d,   %s", key.CompanyID, key.TypedJobID)
	now := time.Now().Unix()
	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value(job_control.JobStatusActive))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(now))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldExpiresAt), expression.Value(now+job_control.JobFinalExpiresInDays*24*60*60))
	condJobStatusExpr := expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusWaitingFileUpload))
	condJobStatusExpr = condJobStatusExpr.Or(expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value(job_control.JobStatusRetry)))
	err := f.jcClient.UpdateJob(key, updateExpr, &condJobStatusExpr)
	if err != nil {
		return nil, err
	}
	return f.jcClient.ReadJob(key)
}

func mergeCommaSeparatedStrings(a, b string) string {
	merged := make(map[string]bool)
	rv := strings.Builder{}
	aA := strings.Split(a, ",")
	bA := strings.Split(b, ",")
	for _, aElement := range aA {
		merged[strings.TrimSpace(aElement)] = true
	}
	for _, bElement := range bA {
		merged[strings.TrimSpace(bElement)] = true
	}
	for element, _ := range merged {
		if strings.TrimSpace(element) != "" {
			rv.WriteString(element)
			rv.WriteString(",")
		}
	}
	return strings.TrimSuffix(rv.String(), ",")
}
