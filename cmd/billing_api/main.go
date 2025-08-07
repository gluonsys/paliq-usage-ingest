package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	log "github.com/sirupsen/logrus"
	"paliq-usage/internal/app/billing_api"

	"paliq-usage/configs"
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
	h, err := billing_api.RouteEndPoints(cfg)

	if err != nil {
		log.Fatalf("Error starting the http handler lambda #{err")
	}
	log.Infof("About to start Lambda")
	billingHttpAdapter := httpadapter.New(h)
	lambda.Start(billingHttpAdapter.ProxyWithContext)
	log.Infof("Started Lambda")

}
