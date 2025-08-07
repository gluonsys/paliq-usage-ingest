package kinesis_lib

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/kinesis"
	log "github.com/sirupsen/logrus"
)

type KinesisPutRecordAPI interface {
	PutRecord(ctx context.Context,
		params *kinesis.PutRecordInput,
		optFns ...func(*kinesis.Options)) (*kinesis.PutRecordOutput, error)
}

func MakePutRecord(c context.Context, api KinesisPutRecordAPI, input *kinesis.PutRecordInput) (*kinesis.PutRecordOutput, error) {
	return api.PutRecord(c, input)
}

type Client struct {
	kinesisClient *kinesis.Client
	stream        string
}

// NewClient creates a single connection client.
func NewClient(ctx context.Context, stream string) (*Client, error) {
	client := &Client{}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	cfg.RetryMode = aws.RetryModeStandard
	cfg.RetryMaxAttempts = 1000
	kinesisClient := kinesis.NewFromConfig(cfg)
	client.kinesisClient = kinesisClient
	client.stream = stream
	return client, nil
}

// PutRecord
// TODO Make it retriable.
func (c *Client) PutRecord(ctx context.Context, record string, partition string) error {
	input := &kinesis.PutRecordInput{
		Data:         []byte(record),
		PartitionKey: &partition,
		StreamName:   &c.stream,
	}
	_, err := MakePutRecord(ctx, c.kinesisClient, input)
	if err != nil {
		log.Error("Error sending to Kinesis..", err)
		return err
	}
	return nil
}
