package sqs_lib

import (
	"github.com/aws/aws-sdk-go/service/sqs/sqsiface"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)
import "github.com/aws/aws-sdk-go/aws/session"
import "github.com/aws/aws-sdk-go/service/sqs"
import "github.com/aws/aws-sdk-go/aws"

type SQS interface {
	SendMessage(message string) error
	SendMessageWithMessageGroupId(messageGroupId string, deduplicationId string, message string) error
	SendMessageBatchWithMessageGroupId(messageGroupId string, deduplicatedMessages map[string]string) error
}

type SqsClient struct {
	client    sqsiface.SQSAPI
	QueueName string
	QueueURL  string
}

func NewSqsClient(queueName, region string) (*SqsClient, error) {
	log.Infof("NewSqsClient for region %s and queue %s", region, queueName)
	sess, err := session.NewSession(&aws.Config{Region: aws.String(region)})
	if err != nil {
		return nil, err
	}
	sqsClient := sqs.New(sess)
	getQueueURLOutput, err := sqsClient.GetQueueUrl(&sqs.GetQueueUrlInput{
		QueueName: aws.String(queueName),
	})
	if err != nil {
		return nil, err
	}
	if getQueueURLOutput == nil {
		return nil, errors.New("internal error sqs Queue getQueueURLOutput is empty")
	}
	return &SqsClient{client: sqsClient, QueueName: queueName, QueueURL: *getQueueURLOutput.QueueUrl}, nil
}

// SendMessage allows max size 256 KB
func (s *SqsClient) SendMessage(message string) error {
	_, err := s.client.SendMessage(&sqs.SendMessageInput{
		QueueUrl:    aws.String(s.QueueURL),
		MessageBody: aws.String(message),
	})
	if err != nil {
		return err
	}
	return nil
}

func (s *SqsClient) SendMessageWithMessageGroupId(messageGroupId string, deduplicationId string, message string) error {
	_, err := s.client.SendMessage(&sqs.SendMessageInput{
		QueueUrl:               aws.String(s.QueueURL),
		MessageGroupId:         aws.String(messageGroupId),
		MessageDeduplicationId: aws.String(deduplicationId),
		// maximum message size 256 KB
		MessageBody: aws.String(message),
	})
	return err
}

func (s *SqsClient) SendMessageBatchWithMessageGroupId(messageGroupId string, deduplicatedMessages map[string]string) error {
	var entries []*sqs.SendMessageBatchRequestEntry
	for deduplicationID, uniqueMessage := range deduplicatedMessages {
		entry := &sqs.SendMessageBatchRequestEntry{Id: &deduplicationID, MessageGroupId: &messageGroupId, MessageDeduplicationId: &deduplicationID, MessageBody: &uniqueMessage}
		entries = append(entries, entry)
		log.Infof("SendMessageBatchWithMessageGroupId entry : MessageGroupID %s, ID %s, ", *entry.MessageGroupId, *entry.Id)
	}

	_, err := s.client.SendMessageBatch(&sqs.SendMessageBatchInput{
		QueueUrl: aws.String(s.QueueURL),
		Entries:  entries,
	})
	if err != nil {
		return err
	}
	return nil
}
