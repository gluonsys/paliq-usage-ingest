package stripe

import (
	"context"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/client"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/commands"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/utils"
)

const (
	maxStripeRetries = 4
	invalidValue     = "invalid Value"
	pageSize         = 500
	ArgPaymentID     = "payment_id"
)

type CommandsHandler struct {
	db           *dal.Queries
	pgxConn      *pgx.Conn
	appRegion    string
	appEnv       string
	stripeClient *client.API
}

func NewCommandsHandler(ctx context.Context, cfg *configs.Config, db *dal.Queries, pgxConn *pgx.Conn) (*CommandsHandler, error) {
	c := &CommandsHandler{}
	c.appEnv = cfg.Environment
	c.appRegion = cfg.Region

	creds, err := utils.GetPaliqIntegrationCreds(c.appEnv, c.appRegion, string(dal.PartnerAppStripe))
	if err != nil {
		log.Error("Could not initialize StripeHandler: : Failed connecting to stripe", err)
		return nil, err
	}

	stripeCreds := creds.(utils.PaliqStripeCredentials)
	config := &stripe.BackendConfig{
		MaxNetworkRetries: stripe.Int64(maxStripeRetries),
	}
	stripeClient := &client.API{}
	stripeClient.Init(stripeCreds.LiveSecret, &stripe.Backends{
		API:     stripe.GetBackendWithConfig(stripe.APIBackend, config),
		Uploads: stripe.GetBackendWithConfig(stripe.UploadsBackend, config),
	})
	c.stripeClient = stripeClient
	c.db = db
	c.pgxConn = pgxConn
	return c, nil
}

func (ch *CommandsHandler) Handle(ctx context.Context, command entities.Command) error {
	switch command.CommandName {
	case commands.CreateCustomer:
		return ch.createCustomer(ctx, command.CommandArgs)
	case commands.DownloadPaymentMethods:
		return ch.downloadStripePaymentMethods(ctx, command.CommandArgs)
	case commands.DownloadPaymentByPaymentID:
		return ch.downloadStripePayment(ctx, command.CommandArgs)
	default:
		log.Infof("unknown command %s", command.CommandName)
	}
	return nil
}
