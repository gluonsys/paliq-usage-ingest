package usage_api

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/job_control"
	"paliq-usage/internal/pkg/kinesis_lib"
	"paliq-usage/internal/pkg/s3_lib"
	"paliq-usage/internal/pkg/tsdb"
	"paliq-usage/internal/pkg/utils"
	"strings"
)

var (
	cfg *configs.Config
	// Error Message Constants may go here as well.
)

const (
	pageSizeParam          = "page_size"
	pageNumberParam        = "page_number"
	fromParam              = "from"
	customerIdParam        = "customer_id"
	fileNameParam          = "file_name"
	uploadJobTypeParam     = "job_type"
	meterGroupParam        = "meter_group"
	meterKeyParam          = "meter_key"
	jobTypeCustomersUpload = "upload_customers"
	jobTypeMetricsUpload   = "upload_metrics"
	jobTypeAnyUpload       = "upload_any"
	postMetricsEndpoint    = "/post-metrics"
	defaultPageSize        = 20
	defaultPageNumber      = 1
)

var (
	getAllCustomersMonthlyServiceUsageCostSummaryEndpoint = fmt.Sprint("/get-all-usages")
	getCustomersMonthlyServiceUsageCostDetailEndpoint     = fmt.Sprintf("/get-usages-by-customer/{%s}/{%s}", customerIdParam, fromParam)
	generateSignedS3URLEndpointForMetricsUpload           = fmt.Sprintf("/generate-metrics-upload-url/{%s}", fileNameParam)
	generateSignedS3URLEndpointForCustomerUpload          = fmt.Sprintf("/generate-customers-upload-url/{%s}", fileNameParam)
	getUploadJobStatuses                                  = fmt.Sprintf("/get-upload-job-statuses/{%s}", uploadJobTypeParam)
	getEventsEndpoint                                     = fmt.Sprint("/get-events")
)

// UsageHandler holds references to all the things used by this lambda. It includes the router, and the APIs
// and the tables etc. used
type UsageHandler struct {
	router                   http.Handler
	KinesisClient            *kinesis_lib.Client
	S3Client                 *s3_lib.S3Client
	metricsIngestionBucket   string
	jcClient                 *job_control.JobControlClient
	db                       *dal.Queries
	PgxConn                  *pgx.Conn
	tsdbClient               *tsdb.TsdbClient
	customersIngestionBucket string
	env                      string
	region                   string
}

// NewUsageHandler The optional arguments opts are used for unit testing to mock the [*]APIs mentioned
// the struct UsageHandler.
func NewUsageHandler(c *configs.Config, opts ...func(u *UsageHandler)) (*UsageHandler, error) {
	ctx := context.Background()
	uH := &UsageHandler{}
	if cfg == nil {
		cfg = c
	}
	log.Infof("Entered NewUsageHandler")
	for _, opt := range opts {
		opt(uH)
	}
	jcClient, err := job_control.NewJobControlClient(c.JobControlTable, c.Region)
	if err != nil {
		log.Error("Could not initialize the Job Control client..", err)
		return nil, err
	}
	uH.jcClient = jcClient
	uH.metricsIngestionBucket = cfg.MetricsIngestionBucket
	if uH.metricsIngestionBucket == "" {
		log.Error("Metrics Ingestion bucket not defined")
		return nil, errors.New("metrics ingestion bucket not defined")
	}

	uH.customersIngestionBucket = cfg.CustomersIngestionBucket
	if uH.customersIngestionBucket == "" {
		log.Error("Customers Ingestion bucket not defined")
		return nil, errors.New("customers ingestion bucket not defined")
	}
	if uH.S3Client == nil {
		s3Client, err := s3_lib.NewS3Client(c.Region)
		if err != nil {
			log.Error("Could not initialize the S3 client..", err)
			return nil, err
		}
		uH.S3Client = s3Client
	}

	if uH.KinesisClient == nil {
		kinesisClient, err := kinesis_lib.NewClient(ctx, c.MetricsKinesisStream)
		if err != nil {
			log.Error("Could not initialize the Kinesis client..", err)
			return nil, err
		}
		uH.KinesisClient = kinesisClient
	}
	if uH.PgxConn == nil {
		dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
		connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
		pgxConn, err := utils.GetPgxLoggingConn(ctx, connStr)
		if err != nil {
			return nil, err
		}
		uH.PgxConn = pgxConn
		queries := dal.New(pgxConn)
		uH.db = queries
	}
	if uH.tsdbClient == nil {
		tsdbOnRds := false
		if cfg.TsdbOnRds == 1 {
			tsdbOnRds = true
			log.Infof(" TSDB on RDS")
		}
		tsdbClient, err := tsdb.NewTsdbClient(ctx, cfg.TsdbHost, cfg.TsdbUser, cfg.TsdbPasswordStore, cfg.TsdbPort, cfg.TsdbDatabase, tsdbOnRds)
		if err != nil {
			log.Error("Could not initialize Aggregator: : Failed connecting to Timescale DB", err)
			return nil, err
		}
		uH.tsdbClient = tsdbClient
	}
	uH.env = c.Environment
	uH.region = c.Region
	log.Infof("Done NewUsageHandler")
	return uH, nil
}

// ServeHTTP The method that plugs in the chi router that maps the various end points supported by this
// lambda.
func (uh *UsageHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	log.Infof("Entered ServeHTTP with URL")
	log.Infof(request.URL.Path)
	writer.Header().Add("Content-Type", "application/json")
	uh.router.ServeHTTP(writer, request)
}

// RouteEndPoints sets up routing for various end points supported by this lambda.
func RouteEndPoints(c *configs.Config, opts ...func(u *UsageHandler)) (*UsageHandler, error) {
	log.Println("Entered RouteEndPoints")
	cfg = c
	usageHandler, err := NewUsageHandler(c, opts...)

	if err != nil {
		return nil, err
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Mount("/v1/usage", usageHandler.getV1UsageRouter())
	r.Mount("/v1/metrics", http.HandlerFunc(usageHandler.receiveOTPLMetrics))

	usageHandler.router = r
	log.Infof("Done RouteEndPoints")
	return usageHandler, nil
}

func (uh *UsageHandler) Shutdown(ctx context.Context) {
	if err := uh.PgxConn.Close(ctx); err != nil {
		log.Errorf(" while shutdown.. %v", err)
	}
	uh.tsdbClient.Close(ctx)
}
