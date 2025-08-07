package billing_api

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/lambda"
	"github.com/aws/aws-sdk-go/service/lambda/lambdaiface"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/s3_lib"
	"paliq-usage/internal/pkg/sqs_lib"
	"paliq-usage/internal/pkg/utils"
	"strings"
)

var (
	cfg *configs.Config
	// Error Message Constants may go here as well.
)

const (
	pageSizeParam     = "page_size"
	pageNumberParam   = "page_number"
	billIdParam       = "bill_id"
	customerIdParam   = "customer_id"
	companyIDParam    = "company_id"
	planIDParam       = "plan_id"
	defaultPageSize   = 20
	defaultPageNumber = 1
	integration       = "integration"
)

var (
	getSummaryBills            = fmt.Sprintf("/get-summary-bills/{%s}/{%s}", utils.FromParam, utils.ToParam)
	getBillDetails             = fmt.Sprintf("/get-bill-detail/{%s}", billIdParam)
	setBillingSchedule         = fmt.Sprintf("/set-billing-schedule/{%s}/{%s}", customerIdParam, planIDParam)
	setBillingScheduleInternal = fmt.Sprintf("/internal/set-billing-schedule/{%s}/{%s}", customerIdParam, planIDParam)
	terminatePlan              = fmt.Sprintf("/terminate-plan/{%s}", planIDParam)
	getBillingSchedule         = fmt.Sprintf("/get-billing-schedule/{%s}/{%s}", customerIdParam, planIDParam)
	getLatestBill              = fmt.Sprintf("/get-latest-bill/{%s}/{%s}", customerIdParam, planIDParam)
	getBillPdfPreSignedUrl     = fmt.Sprintf("/get-bill-pdf-presigned-url/{%s}", billIdParam)

	approveBill         = fmt.Sprintf("/approve-bill/{%s}", billIdParam)
	setupPaymentWebhook = fmt.Sprintf("/setup-payment-webhook/{%s}", integration)

	showCustomersAndPlansComparisons = fmt.Sprintf("/show-customers-plans-comparisons")
)

// BillingHandler holds references to all the things used by this lambda. It includes the router, and the APIs
// and the tables etc used
type BillingHandler struct {
	router                   http.Handler
	s3Client                 *s3_lib.S3Client
	db                       *dal.Queries
	pgxConn                  *pgx.Conn
	commandsExAsyncSQSClient *sqs_lib.SqsClient
	commandsExAsyncSQS       string
	lambdaClient             lambdaiface.LambdaAPI
	CommandsExecutorArn      string
	billPdfBucket            string
	appRegion                string
	appEnv                   string
	webhookEndpoint          string
}

// NewBillingHandler The optional arguments opts are used for unit testing to mock the [*]APIs mentioned
// the struct BillingHandler.
func NewBillingHandler(c *configs.Config, opts ...func(u *BillingHandler)) (*BillingHandler, error) {
	ctx := context.Background()
	uH := &BillingHandler{}
	uH.billPdfBucket = c.BillsStoreBucket
	if cfg == nil {
		cfg = c
	}
	log.Infof("Entered NewBillingHandler")
	for _, opt := range opts {
		opt(uH)
	}

	if uH.s3Client == nil {
		s3Client, err := s3_lib.NewS3Client(c.Region)
		if err != nil {
			log.Error("Could not initialize the S3 client..", err)
			return nil, err
		}
		uH.s3Client = s3Client
	}

	if uH.pgxConn == nil {
		dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
		connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)

		pgxConn, err := utils.GetPgxLoggingConn(ctx, connStr)
		if err != nil {
			return nil, err
		}
		uH.pgxConn = pgxConn
		queries := dal.New(pgxConn)
		uH.db = queries
	}
	uH.appEnv = cfg.Environment
	uH.appRegion = cfg.Region
	uH.webhookEndpoint = cfg.WebhookEndpoint
	commandsExAsyncSQSClient, err := sqs_lib.NewSqsClient(cfg.CommandExAsyncSQSName, cfg.Region)
	if err != nil {
		log.Error("Could not initialize sqs client..", err)
		return nil, err
	}
	uH.commandsExAsyncSQSClient = commandsExAsyncSQSClient
	uH.CommandsExecutorArn = cfg.ExecutorLambdaArn
	if uH.lambdaClient == nil {
		sess := session.Must(session.NewSessionWithOptions(session.Options{
			SharedConfigState: session.SharedConfigEnable,
		}))
		client := lambda.New(sess, &aws.Config{Region: &cfg.Region})
		uH.lambdaClient = client
	}
	log.Infof("Done NewBillingHandler")
	return uH, nil
}

// ServeHTTP The method that plugs in the chi router that maps the various end points supported by this
// lambda.
func (bh *BillingHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	log.Infof("Entered ServeHTTP with URL")
	log.Infof(request.URL.Path)
	writer.Header().Add("Content-Type", "application/json")
	bh.router.ServeHTTP(writer, request)
}

// RouteEndPoints sets up routing for various end points supported by this lambda.
func RouteEndPoints(c *configs.Config, opts ...func(u *BillingHandler)) (*BillingHandler, error) {
	log.Println("Entered RouteEndPoints")
	cfg = c
	billingHandler, err := NewBillingHandler(c, opts...)

	if err != nil {
		return nil, err
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Mount("/v1/billing", billingHandler.getV1BillingRouter())
	r.Mount("/v1/payment", billingHandler.getV1PaymentRouter())
	r.Mount("/v1/plan_comparisons", billingHandler.getV1PlanComparisonsRouter())
	billingHandler.router = r
	log.Infof("Done RouteEndPoints")
	return billingHandler, nil
}

func (bh *BillingHandler) Shutdown(ctx context.Context) {
	bh.pgxConn.Close(ctx)
}
