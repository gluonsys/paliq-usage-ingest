package access_mgmt_api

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
	// Error Message Constants may go here as well.
)

const (
	pageSizeParam     = "page_size"
	pageNumberParam   = "page_number"
	statusParam       = "status"
	keyIDParam        = "key_id"
	defaultPageSize   = 20
	defaultPageNumber = 1
)

var (
	getApiKeys      = fmt.Sprint("/get-api-keys")
	generateApiKey  = fmt.Sprint("/generate-api-key")
	deleteApiKey    = fmt.Sprintf("/delete-api-key/{%s}", keyIDParam)
	setApiKeyStatus = fmt.Sprintf("/set-api-key-status/{%s}/{%s}", keyIDParam, statusParam)
)

// AccessMgmtHandler holds references to all the things used by this lambda. It includes the router, and the APIs
// and the tables etc used
type AccessMgmtHandler struct {
	router               http.Handler
	chiR                 chi.Router
	db                   *dal.Queries
	PgxConn              *pgx.Conn
	readOnlyPolicyName   string
	allowWritePolicyName string
	apiKeySecret         string
	hashSalt             string
	region               string
}

// NewAccessMgmtHandler The optional arguments opts are used for unit testing to mock the [*]APIs mentioned
// the struct AccessMgmtHandler.
func NewAccessMgmtHandler(c *configs.Config, opts ...func(u *AccessMgmtHandler)) (*AccessMgmtHandler, error) {
	ctx := context.Background()
	uH := &AccessMgmtHandler{}
	if cfg == nil {
		cfg = c
	}
	log.Infof("Entered NewAccessMgmtHandler")

	if cfg == nil {
		log.Infof("Done NewAccessMgmtHandler with Nil Config!")
		return uH, nil
	}
	for _, opt := range opts {
		opt(uH)
	}
	uH.region = c.Region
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
		uH.readOnlyPolicyName = c.ReadOnlyPolicyName
		uH.allowWritePolicyName = c.AllowWritePolicyName
	}
	uH.apiKeySecret = c.ApiKeySecret
	uH.hashSalt = c.HashSalt
	log.Infof("Done NewAccessMgmtHandler")
	return uH, nil
}

// ServeHTTP The method that plugs in the chi router that maps the various end points supported by this
// lambda.
func (amh *AccessMgmtHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	log.Infof("Entered ServeHTTP with URL")
	log.Infof(request.URL.Path)
	writer.Header().Add("Content-Type", "application/json")
	amh.router.ServeHTTP(writer, request)
}

// RouteEndPoints sets up routing for various end points supported by this lambda.
func RouteEndPoints(c *configs.Config, opts ...func(u *AccessMgmtHandler)) (*AccessMgmtHandler, error) {
	log.Println("Entered RouteEndPoints")
	cfg = c
	accessMgmtHandler, err := NewAccessMgmtHandler(c, opts...)

	if err != nil {
		return nil, err
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Mount("/v1/access_mgmt", accessMgmtHandler.getV1AccessMgmtRouter())

	accessMgmtHandler.router = r
	accessMgmtHandler.chiR = r
	log.Infof("Done RouteEndPoints")
	return accessMgmtHandler, nil
}

func (amh *AccessMgmtHandler) Shutdown(ctx context.Context) {
	amh.PgxConn.Close(ctx)
}

func (amh *AccessMgmtHandler) GenerateDoc(gd func(router chi.Routes)) {
	gd(amh.chiR)
}
