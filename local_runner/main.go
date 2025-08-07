package main

/*
import (
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	"github.com/google/uuid"
	"log"
	"paliq-usage/internal/pkg/dynamo_dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/job_control"
	"time"
)

func main() {
	/*config := &configs.Config{
		Environment:          "e2e",
		Region:               "us-west-2",
		MetricsKinesisStream: "Paliq-Metrics_Stream-e2e",
		MetricsIngestionBucket:      "metrics-upload.e2e.paliq.io",
	}

	jc, err := dynamo_dal.NewDalClient("job-control-e2e-us-west-2", "us-west-2")
	if err != nil {
		log.Fatal(err)
	}
	now := time.Now().Unix()
	jobID := uuid.New().String()
	ownerID := uuid.New().String()
	job := entities.TypedJob{
		CompanyID: int64(1),
		JobID:     jobID,
		Status:    "DONE",
		CreatedAt: now,
		UpdatedAt: now,
		ExpiresAt: now + 1000,
		Owner:     ownerID,
	}
	jobKey := entities.JobCompositeKey{
		CompanyID:  int64(1),
		TypedJobID: "875d72b9-1114-4603-9036-56589aac760c",
	}

	updateExpr := expression.UpdateBuilder{}
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatus), expression.Value("ACTIVE"))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldUpdatedAt), expression.Value(job.UpdatedAt))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldExpiresAt), expression.Value(job.ExpiresAt))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldStatusDetail), expression.Value(job.DetailedStatus))
	updateExpr = updateExpr.Set(expression.Name(job_control.DynamoFieldOwner), expression.Value(""))
	condExpr := expression.Name(job_control.DynamoFieldStatus).Equal(expression.Value("DONE")).
		And(expression.Name(job_control.DynamoFieldOwner).Equal(expression.Value("0e512115-d8fe-4f87-ad40-5f890722528c")))
	jc.Update(jobKey, updateExpr, &condExpr)

	if err != nil {
		log.Println(err)
	}

	i, err := jc.Read(jobKey)
	if err != nil {
		log.Println(err)
	} else {
		log.Println("Got From Read: \n", (i))
	}

	j := entities.TypedJob{}

	err = dynamodbattribute.UnmarshalMap(i, &j)

	log.Println("After unmarshalling...\n", j)
}
*/
