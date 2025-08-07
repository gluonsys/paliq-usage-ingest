package dynamo_dal

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	log "github.com/sirupsen/logrus"
)

type Dal interface {
	Add(record interface{}) error
	Update(compositeKey interface{}, updateExpr expression.UpdateBuilder, condExpr *expression.ConditionBuilder) error
	Read(compositeKey interface{}) (map[string]*dynamodb.AttributeValue, error)
	Delete(compositeKey interface{}, condExpr *expression.ConditionBuilder) error
	Query(qInput *dynamodb.QueryInput) (*dynamodb.QueryOutput, error)
}

type DalClient struct {
	table        string
	dynamoClient *dynamodb.DynamoDB
}

func NewDalClient(tableName, region string) (*DalClient, error) {
	log.Infof("NewDalClient for region %s table queue %s", region, tableName)
	sess, err := session.NewSession(&aws.Config{Region: aws.String(region)})
	if err != nil {
		return nil, err
	}
	d := &DalClient{table: tableName}
	dSvc := dynamodb.New(sess)
	d.dynamoClient = dSvc
	return d, nil
}

func (d DalClient) Add(record interface{}) error {
	av, err := dynamodbattribute.MarshalMap(record)
	if err != nil {
		log.Errorf("Got error marshalling new item: %s", err)
		return err
	}
	input := &dynamodb.PutItemInput{
		Item:      av,
		TableName: aws.String(d.table),
	}
	_, err = d.dynamoClient.PutItem(input)
	if err != nil {
		log.Errorf("Got error calling PutItem: %s", err)
		return err
	}
	return nil
}

func (d DalClient) Update(compositeKey interface{}, updateExpr expression.UpdateBuilder, condExpr *expression.ConditionBuilder) error {
	key, err := dynamodbattribute.MarshalMap(compositeKey)
	var input *dynamodb.UpdateItemInput
	if err != nil {
		log.Errorf("Got error marshalling key for UpdateItem: %s", err)
		return err
	}
	update, err := expression.NewBuilder().WithUpdate(updateExpr).Build()
	if err != nil {
		log.Errorf("Got error building Update expression: %s", err)
		return err
	}
	if condExpr != nil {
		mergedExpressionBuilder := expression.NewBuilder()
		mergedExpressionBuilder = mergedExpressionBuilder.WithUpdate(updateExpr)
		mergedExpressionBuilder = mergedExpressionBuilder.WithCondition(*condExpr)
		mergedExpression, err := mergedExpressionBuilder.Build()
		if err != nil {
			log.Errorf("Got error building the merged expression : %s", err)
			return err
		}

		input = &dynamodb.UpdateItemInput{
			TableName:                 aws.String(d.table),
			Key:                       key,
			UpdateExpression:          mergedExpression.Update(),
			ExpressionAttributeNames:  mergedExpression.Names(),
			ExpressionAttributeValues: mergedExpression.Values(),
			ConditionExpression:       mergedExpression.Condition(),
		}
	} else {
		input = &dynamodb.UpdateItemInput{
			TableName:                 aws.String(d.table),
			Key:                       key,
			UpdateExpression:          update.Update(),
			ExpressionAttributeNames:  update.Names(),
			ExpressionAttributeValues: update.Values(),
		}
	}
	_, err = d.dynamoClient.UpdateItem(input)
	if err != nil {
		log.Errorf("Got error calling UpdateItem: updateExpr:%s, condExpr:%s erro: %s ", input.UpdateExpression, input.ConditionExpression, err.Error())
		return err
	}
	return nil
}

func (d DalClient) Read(compositeKey interface{}) (map[string]*dynamodb.AttributeValue, error) {
	key, err := dynamodbattribute.MarshalMap(compositeKey)
	if err != nil {
		log.Errorf("Got error marshalling key: %v, error %v", key, err)
		return nil, err
	}
	input := &dynamodb.GetItemInput{
		TableName: aws.String(d.table),
		Key:       key,
	}

	result, err := d.dynamoClient.GetItem(input)
	if err != nil {
		log.Errorf("Got error calling get item for key: %v, error %v", key, err)
		return nil, err
	}
	if result.Item == nil {
		log.Errorf("Could not find item for key:: %v, error %v", key, err)
		return nil, nil
	}
	return result.Item, nil
}

func (d DalClient) Delete(compositeKey interface{}, condExpr *expression.ConditionBuilder) error {
	//TODO implement me
	panic("implement me")
}

func (d DalClient) Query(qInput *dynamodb.QueryInput) (*dynamodb.QueryOutput, error) {
	qInput.TableName = aws.String(d.table)
	qOut, err := d.dynamoClient.Query(qInput)
	if err != nil {
		log.Errorf("Error scanning for %s", qInput)
		return &dynamodb.QueryOutput{}, nil
	}
	return qOut, nil
}
