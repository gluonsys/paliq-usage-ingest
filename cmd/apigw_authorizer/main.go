package main

import (
	"context"
	"github.com/aws/aws-lambda-go/lambda"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/app/apigw_authorizer"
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
	ctx := context.Background()
	a, err := apigw_authorizer.NewAuthorizer(ctx, cfg)
	defer a.Shutdown(ctx)
	if err != nil {
		log.Fatalf("Error starting the http handler lambda #{err")
	}
	log.Infof("About to start Lambda")

	lambda.Start(a.Handle)
	log.Infof("Started Lambda")

}
