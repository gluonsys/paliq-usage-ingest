package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	log "github.com/sirupsen/logrus"

	"paliq-usage/configs"

	"paliq-usage/internal/app/usage_api"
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
	h, err := usage_api.RouteEndPoints(cfg)

	if err != nil {
		log.Fatalf("Error starting the http handler lambda #{err")
	}
	log.Infof("About to start Lambda")
	usageHttpAdapter := httpadapter.New(h)
	lambda.Start(usageHttpAdapter.ProxyWithContext)
	log.Infof("Started Lambda")

}
