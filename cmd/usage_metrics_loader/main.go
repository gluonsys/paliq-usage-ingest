package main

import (
	"context"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/app/usage_metrics_loader"

	"github.com/aws/aws-lambda-go/lambda"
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
	metricsLoader, err := usage_metrics_loader.NewMetricsLoader(ctx, cfg)
	log.Println("Entered main ")

	if err != nil {
		log.Fatalf("Error starting the metrics_loader lambda #{err")
	}
	log.Println("About to start Lambda")
	defer metricsLoader.Shutdown(ctx)
	lambda.Start(metricsLoader.LoadMetrics)
	log.Println("Started Lambda")

}
