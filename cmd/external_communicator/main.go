package main

import (
	"context"
	"github.com/aws/aws-lambda-go/lambda"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/app/external_communicator"
)

//TODO Fix lambda contexts all over
func main() {
	log.Info("Starting..")
	cfg := configs.GetConfig()
	log.Info(cfg)
	logLevel, err := log.ParseLevel(cfg.LogLevel)
	if err != nil {
		log.Errorf(" error setting log level to %s, got error:%v", cfg.LogLevel, err)
	}
	log.SetLevel(logLevel)
	ctx := context.Background()
	s, err := external_communicator.NewExternalCommunicator(ctx, cfg)
	defer s.Shutdown(ctx)
	if err != nil {
		log.Error("Couldn't initialize the lambda..")
		return
	}

	lambda.Start(s.ConsumeSQSEvent)
}
