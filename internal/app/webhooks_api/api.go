package webhooks_api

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
	"paliq-usage/internal/pkg/utils"
	"strings"
)

var (
	cfg *configs.Config
)

const (
	companyUIDParam = "companyUID"
)

var (
	stripeWebhook = fmt.Sprintf("/stripe/{%s}", companyUIDParam)
)

type WebhookHandler struct {
	router  http.Handler
	chiR    chi.Router
	db      *dal.Queries
	PgxConn *pgx.Conn
}

// NewWebhookHandler The optional arguments opts are used for unit testing to mock the [*]APIs mentioned
// the struct WebhookHandler.
func NewWebhookHandler(c *configs.Config, opts ...func(u *WebhookHandler)) (*WebhookHandler, error) {
	ctx := context.Background()
	uH := &WebhookHandler{}
	if cfg == nil {
		cfg = c
	}
	log.Infof("Entered NewWebhookHandler")

	if cfg == nil {
		log.Infof("Done NewWebhookHandler with Nil Config!")
		return uH, nil
	}
	for _, opt := range opts {
		opt(uH)
	}
	if uH.PgxConn == nil {
		dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
		connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)

		pgxConn, err := pgx.Connect(ctx, connStr)
		if err != nil {
			log.Error("Could not initialize  Billing API: : Failed connecting to Postgres App DB", err)
			return nil, err
		}
		uH.PgxConn = pgxConn
		queries := dal.New(pgxConn)
		uH.db = queries
	}
	log.Infof("Done NewWebhookHandler")
	return uH, nil
}

// ServeHTTP The method that plugs in the chi router that maps the various end points supported by this
// lambda.
func (wh *WebhookHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	log.Infof("Entered ServeHTTP with URL")
	log.Infof(request.URL.Path)
	writer.Header().Add("Content-Type", "application/json")
	wh.router.ServeHTTP(writer, request)
}

// RouteEndPoints sets up routing for various end points supported by this lambda.
func RouteEndPoints(c *configs.Config, opts ...func(u *WebhookHandler)) (*WebhookHandler, error) {
	log.Println("Entered RouteEndPoints")
	cfg = c
	wh, err := NewWebhookHandler(c, opts...)

	if err != nil {
		return nil, err
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Mount("/v1", wh.getV1Router())

	wh.router = r
	wh.chiR = r
	log.Infof("Done RouteEndPoints")
	return wh, nil
}

func (wh *WebhookHandler) Shutdown(ctx context.Context) {
	wh.PgxConn.Close(ctx)
}

func (wh *WebhookHandler) GenerateDoc(gd func(router chi.Routes)) {
	gd(wh.chiR)
}
