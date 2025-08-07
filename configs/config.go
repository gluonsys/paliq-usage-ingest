package configs

import (
	"fmt"
	"log"

	"github.com/kelseyhightower/envconfig"
)

var (
	AppVersion string
	cfg        Config
)

func init() {
	err := envconfig.Process("usage", &cfg)
	if err != nil {
		log.Fatalf("Unable to read config file, error: #{err}")
	}
	log.Println(fmt.Sprintln(cfg))
}

type Config struct {
	Environment                          string `default:"e2e"`
	Region                               string
	TsdbHost                             string
	TsdbUser                             string
	TsdbPasswordStore                    string
	TsdbDatabase                         string
	TsdbPort                             string
	TsdbOnRds                            int `default:"0"`
	DbUrl                                string
	DbPort                               int
	DbUser                               string
	DbPasswordStore                      string
	DbName                               string
	BillingSchedulerOutSQSName           string
	ReconciliationSchedulerOutSQSName    string
	InvoiceSchedulerOutSQSName           string
	IntegrationsSchedulerOutSQSName      string
	IntegrationsAutoMergeAccountsSQSName string
	CommandExAsyncSQSName                string
	AggregationSchedulerOutSQSName       string
	AggregationAdhocOutSQSName           string
	MeterCreatorSchedulerOutSQSName      string
	IsAdhocAggregator                    bool `default:"true""`
	AggregationBackSweepWindowWidthHrs   int  `default:"5"`
	AggregationBucketWidthHrs            int
	MaxAggregationRetries                int
	MetricsKinesisStream                 string
	PostProcessingSQSName                string
	MetricsIngestionBucket               string
	CustomersIngestionBucket             string
	IntegrationsDownloadsBucket          string
	JobControlTable                      string
	MaxChunkBytes                        int
	MaxChunkWorkersSize                  int
	MaxJobTimeOverSeconds                int
	MaxMetricsInRequest                  int
	LogLevel                             string `default:"INFO"`
	ReadOnlyPolicyName                   string
	AllowWritePolicyName                 string
	ApiKeySecret                         string
	HashSalt                             string
	UserPoolId                           string
	AppClientId                          string
	AdminAppClientId                     string
	AdminPoolId                          string
	BillsStoreBucket                     string
	WebhookEndpoint                      string
	InvoiceEmailFrom                     string
	ExecutorLambdaArn                    string
	ReconciliationSchedulerLambdaArn     string
}

func GetConfig() *Config {
	return &cfg
}
