package main

import (
	"context"
	"github.com/aws/aws-lambda-go/lambda"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/app/usage_aggregator"
)

// TODO Fix lambda contexts all over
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
	s, err := usage_aggregator.NewAggregator(ctx, cfg)
	defer s.ShutDown(ctx)
	if err != nil {
		log.Error("Couldn't initialize the lambda..")
		return
	}

	lambda.Start(s.ConsumeSQSEvent)
}
