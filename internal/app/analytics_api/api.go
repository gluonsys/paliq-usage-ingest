package analytics_api

import (
	"context"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"net/http"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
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
	defaultPageSize        = 20
	defaultPageNumber      = 1
	unsupportedGranularity = "unsupported usage granularity"
)

var (
	getTotalConsumption             = fmt.Sprintf("/get-total-consumption")
	getMonthlyConsumptionByCustomer = fmt.Sprintf("/get-monthly-by-customer")
	getMonthlyConsumptionByService  = fmt.Sprintf("/get-monthly-by-service")
	getUsagePatterns                = fmt.Sprintf("/get-usage-patterns")
	linkTemplate                    = "/v1/analytics%s?page_size=%d&page_number=%d"
)

// AnalyticsHandler holds references to all the things used by this lambda. It includes the router, and the APIs
// and the tables etc used
type AnalyticsHandler struct {
	router     http.Handler
	db         *dal.Queries
	PgxConn    *pgx.Conn
	tsdbClient *tsdb.TsdbClient
	region     string
}

// NewAnalyticsHandler The optional arguments opts are used for unit testing to mock the [*]APIs mentioned
// the struct AnalyticsHandler.
func NewAnalyticsHandler(c *configs.Config, opts ...func(u *AnalyticsHandler)) (*AnalyticsHandler, error) {
	ctx := context.Background()
	aH := &AnalyticsHandler{}
	if cfg == nil {
		cfg = c
	}
	log.Infof("Entered NewAnalyticsHandler")
	for _, opt := range opts {
		opt(aH)
	}
	aH.region = c.Region
	if aH.PgxConn == nil {
		dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
		connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)

		pgxConn, err := pgx.Connect(ctx, connStr)
		if err != nil {
			log.Error("Could not initialize  Billing API: : Failed connecting to Postgres App DB", err)
			return nil, err
		}
		aH.PgxConn = pgxConn
		queries := dal.New(pgxConn)
		aH.db = queries
	}
	/*tsdbClient, err := tsdb.NewTsdbClient(ctx, cfg.TsdbHost, cfg.TsdbUser, cfg.TsdbPasswordStore, cfg.TsdbPort, cfg.TsdbDatabase)
	if err != nil {
		log.Error("Could not initialize AnalyticsHandler: : Failed connecting to Timescale DB", err)
		return nil, err
	}
	aH.tsdbClient = tsdbClient*/
	log.Infof("Done NewAnalyticsHandler")
	return aH, nil
}

// ServeHTTP The method that plugs in the chi router that maps the various end points supported by this
// lambda.
func (ah *AnalyticsHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	log.Infof("Entered ServeHTTP with URL")
	log.Infof(request.URL.Path)
	writer.Header().Add("Content-Type", "application/json")
	ah.router.ServeHTTP(writer, request)
}

// RouteEndPoints sets up routing for various end points supported by this lambda.
func RouteEndPoints(c *configs.Config, opts ...func(u *AnalyticsHandler)) (*AnalyticsHandler, error) {
	log.Println("Entered RouteEndPoints")
	cfg = c
	analyticsHandler, err := NewAnalyticsHandler(c, opts...)

	if err != nil {
		return nil, err
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Mount("/v1/analytics", analyticsHandler.getV1AnalyticsRouter())

	analyticsHandler.router = r
	log.Infof("Done RouteEndPoints")
	return analyticsHandler, nil
}

func (ah *AnalyticsHandler) Shutdown(ctx context.Context) {
	ah.PgxConn.Close(ctx)
	//ah.tsdbClient.Close(ctx)
}
