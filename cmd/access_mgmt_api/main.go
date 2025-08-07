package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/app/access_mgmt_api"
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
	h, err := access_mgmt_api.RouteEndPoints(cfg)

	if err != nil {
		log.Fatalf("Error starting the http handler lambda #{err")
	}
	log.Infof("About to start Lambda")
	accessMgmtAdaptor := httpadapter.New(h)
	lambda.Start(accessMgmtAdaptor.ProxyWithContext)
	log.Infof("Started Lambda")

}
