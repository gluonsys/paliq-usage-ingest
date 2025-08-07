package job_control

import (
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/pkg/dynamo_dal"
	"paliq-usage/internal/pkg/entities"
	"strconv"
)

type JobControl interface {
	AddJob(job entities.TypedJob) error
	ReadJob(key TypedJobCompositeKey) (*entities.TypedJob, error)
	DeleteJob(key TypedJobCompositeKey, condExpr *expression.ConditionBuilder) error
	UpdateJob(key TypedJobCompositeKey, updateExpr expression.UpdateBuilder, condExpr *expression.ConditionBuilder) error
	GetJobs(companyID int64, typedJobPrefix string) ([]entities.TypedJob, error)
}

type JobControlClient struct {
	dDal *dynamo_dal.DalClient
}

func NewJobControlClient(tableName, region string) (*JobControlClient, error) {
	log.Infof("NewJobControlClient for region %s table queue %s", region, tableName)
	dDal, err := dynamo_dal.NewDalClient(tableName, region)
	if err != nil {
		return nil, err
	}
	j := &JobControlClient{dDal: dDal}
	return j, nil
}

func (jc *JobControlClient) AddJob(job entities.TypedJob) error {
	log.Infof("Adding job %v", job)
	err := jc.dDal.Add(job)
	if err != nil {
		log.Errorf("Got error calling PutItem: %s", err)
		return err
	}
	return nil
}

func (jc *JobControlClient) ReadJob(key TypedJobCompositeKey) (*entities.TypedJob, error) {
	log.Infof("reading companyID  %d and jobID %s", key.CompanyID, key.TypedJobID)

	result, err := jc.dDal.Read(key)
	if err != nil {
		log.Errorf("Got error calling get job for key: %v, error %v", key, err)
		return nil, err
	}
	if result == nil {
		log.Errorf("Could not find job for key:: %v, error %v", key, err)
		return nil, nil
	}
	job := entities.TypedJob{}

	err = dynamodbattribute.UnmarshalMap(result, &job)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("Couldn't unmarshal job for key : %v, error %v", key, err))
	}
	return &job, nil
}

func (jc *JobControlClient) UpdateJob(key TypedJobCompositeKey, updateExpr expression.UpdateBuilder, condExpr *expression.ConditionBuilder) error {
	return jc.dDal.Update(key, updateExpr, condExpr)
}

func (jc *JobControlClient) DeleteJob(key TypedJobCompositeKey, condExpr *expression.ConditionBuilder) error {
	return nil
}

func (jc *JobControlClient) GetJobs(companyID int64, typedJobPrefix string) ([]entities.TypedJob, error) {
	qInput := &dynamodb.QueryInput{
		KeyConditionExpression: aws.String(fmt.Sprintf("#%s = :CID and begins_with(#%s,:JobID)", DynamoFieldCID, DynamoFieldJobID)),
		ExpressionAttributeNames: map[string]*string{
			fmt.Sprintf("#%s", DynamoFieldCID):   aws.String(DynamoFieldCID),
			fmt.Sprintf("#%s", DynamoFieldJobID): aws.String(DynamoFieldJobID),
		},
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":CID": {
				N: aws.String(strconv.FormatInt(companyID, 10)),
			},
			":JobID": {
				S: aws.String(typedJobPrefix),
			},
		},
	}
	qInput.SetLimit(int64(10000))

	qOut, err := jc.dDal.Query(qInput)
	if err != nil {
		return nil, err
	}
	var typedJobs []entities.TypedJob
	for _, item := range qOut.Items {
		job := entities.TypedJob{}
		err = dynamodbattribute.UnmarshalMap(item, &job)
		if err != nil {
			return nil, errors.New(fmt.Sprintf("Couldn't unmarshal job for key : %v, error %v", item, err))
		}
		typedJobs = append(typedJobs, job)
	}
	return typedJobs, nil
}
