package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/app/usage_file_ingester"
)

func main() {
	log.Info("Starting..")
	cfg := configs.GetConfig()
	log.Info(cfg)
	logLevel, err := log.ParseLevel(cfg.LogLevel)
	if err != nil {
		log.Errorf(" error setting log level to %s, got error:%v", cfg.LogLevel, err)
	}
	log.SetLevel(logLevel)
	s, err := usage_file_ingester.NewFileIngester(cfg)
	if err != nil {
		log.Error("Couldn't initialize the lambda..")
		return
	}
	lambda.Start(s.ConsumeSQSEvent)
}
