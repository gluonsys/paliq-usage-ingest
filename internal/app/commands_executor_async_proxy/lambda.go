package commands_executor_async_proxy

import (
	"context"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/lambda"
	"github.com/aws/aws-sdk-go/service/lambda/lambdaiface"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
)

type CommandsExecutorAsyncProxy struct {
	appRegion           string
	appEnv              string
	lambdaClient        lambdaiface.LambdaAPI
	CommandsExecutorArn string
}

func NewCommandsExecutorAsyncProxy(ctx context.Context, cfg *configs.Config, opts ...func(s *CommandsExecutorAsyncProxy)) (*CommandsExecutorAsyncProxy, error) {
	a := &CommandsExecutorAsyncProxy{}
	a.appEnv = cfg.Environment
	a.appRegion = cfg.Region
	a.CommandsExecutorArn = cfg.ExecutorLambdaArn
	if a.lambdaClient == nil {
		sess := session.Must(session.NewSessionWithOptions(session.Options{
			SharedConfigState: session.SharedConfigEnable,
		}))
		client := lambda.New(sess, &aws.Config{Region: &cfg.Region})
		a.lambdaClient = client
	}

	return a, nil
}

func (r *CommandsExecutorAsyncProxy) ConsumeSQSEvent(lCtx context.Context, events *events.SQSEvent) error {
	log.Debug("Event: ", events)
	record := events.Records[0]
	result, err := r.lambdaClient.Invoke(
		&lambda.InvokeInput{FunctionName: &r.CommandsExecutorArn,
			Payload: []byte(record.Body)})
	if err == nil {
		log.Infof(" Events %v, rsult: %d", events, result.StatusCode)
	}
	return err
}
