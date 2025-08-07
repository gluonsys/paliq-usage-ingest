package apigw_authorizer

import (
	"context"
	"fmt"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/jackc/pgx/v4"
	"github.com/lestrrat-go/jwx/v2/jwk"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/utils"
	"strings"
)

const (
	companiesPathContext    = "companies"
	usersPathContext        = "users"
	authorizationHeader     = "authorization"
	subKey                  = "sub"
	userNameKey             = "cognito:username"
	rolesKey                = "cognito:roles"
	preferredRoleKey        = "cognito:preferred_role"
	userIDKey               = "user_id"
	companyIDKey            = "company_id"
	tokenUseKey             = "token_use"
	companyNameKey          = "company_name"
	companyUuidKey          = "company_uuid"
	policyCacheFreshSeconds = 450
	apiKeyPrefix            = "api-key"
	maxGetPolicyAttempts    = 30
)

var (
	blockingPolicyDocument = events.APIGatewayCustomAuthorizerPolicy{
		Version:   "2012-10-17",
		Statement: []events.IAMPolicyStatement{{Action: []string{"*"}, Effect: "DENY", Resource: []string{"*"}}},
	}
)

type Authorizer struct {
	db                   *dal.Queries
	pgxConn              *pgx.Conn
	readOnlyPolicyName   string
	allowWritePolicyName string
	apiKeySecret         string
	hashSalt             []byte
	region               string
	userPoolId           string
	appClientId          string
	adminAppClientId     string
	adminPoolId          string
	userKeys             jwk.Set
	adminKeys            jwk.Set
	roleToPolicyMap      map[string]events.APIGatewayCustomAuthorizerPolicy
	env                  string
	iam                  *iam.Client
}

func NewAuthorizer(ctx context.Context, c *configs.Config, opts ...func(s *Authorizer)) (*Authorizer, error) {
	log.Info("NewAuthorizer, and cfg is ", c)
	auth := &Authorizer{}
	for _, opt := range opts {
		opt(auth)
	}
	dbPassword, err := utils.GetParameterWithDecryption(c.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", c.DbUser, dbPassword, strings.Split(c.DbUrl, ":")[0], c.DbPort, c.DbName)

	pgxConn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Error("Could not initialize the Authorizer: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	auth.region = c.Region
	auth.env = c.Environment
	auth.pgxConn = pgxConn
	queries := dal.New(pgxConn)
	auth.db = queries
	auth.adminAppClientId = c.AdminAppClientId
	auth.userPoolId = c.UserPoolId
	auth.adminPoolId = c.AdminPoolId
	auth.appClientId = c.AppClientId
	auth.apiKeySecret = c.ApiKeySecret

	auth.hashSalt, err = utils.GetHashSalt(c.ApiKeySecret, c.Region)
	if err != nil {
		log.Error("Could not initialize the Authorizer: : Failed to get keys for user pool", err)
		return nil, err
	}

	auth.userKeys, err = GetKeySet(ctx, auth.region, auth.userPoolId)
	if err != nil {
		log.Error("Could not initialize the Authorizer: : Failed to get keys for user pool", err)
		return nil, err
	}

	auth.adminKeys, err = GetKeySet(ctx, auth.region, auth.adminPoolId)
	if err != nil {
		log.Error("Could not initialize the Authorizer: : Failed to get keys for admin pool", err)
		return nil, err
	}

	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Errorf(" couldn't load default config..%v", err)
		return nil, err
	}
	auth.iam = iam.NewFromConfig(cfg)

	refresh := func(maxRetries int) error {
		var err error
		for i := 0; i < maxRetries; i++ {
			auth.roleToPolicyMap, err = getIamPoliciesByRoles(ctx, c.Environment, auth.iam)
			if err == nil {
				log.Infof(" Updated Policies cache!")
				break
			}
			log.Errorf(" Retrying: attempt number %d refreshing Policies cache!", i+1)
		}
		return err
	}
	err = refresh(maxGetPolicyAttempts)

	if err != nil {
		log.Errorf(" couldn't get IAM policies at initialization time..%v", err)
	}

	log.Infof("Done NewAuthorizer")
	return auth, nil
}

func (auth *Authorizer) Handle(ctx context.Context, event events.APIGatewayV2CustomAuthorizerV2Request) (
	events.APIGatewayV2CustomAuthorizerIAMPolicyResponse, error) {
	log.Debugf("Entering Handle..")
	authorization := event.Headers[authorizationHeader]
	if strings.HasPrefix(authorization, apiKeyPrefix) {
		return auth.handleApiKey(event.RouteKey, strings.TrimSpace(strings.TrimPrefix(authorization, apiKeyPrefix)))
	} else {
		return auth.handleJwt(ctx, event)
	}
}

func (auth *Authorizer) Shutdown(ctx context.Context) {
	auth.pgxConn.Close(ctx)
}
