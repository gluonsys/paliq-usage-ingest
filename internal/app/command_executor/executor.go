package command_executor

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/app/command_executor/local"
	"paliq-usage/internal/app/command_executor/stripe"
	"paliq-usage/internal/pkg/commands"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
	"paliq-usage/internal/pkg/paliq_errors"
	"paliq-usage/internal/pkg/utils"
	"strconv"
	"strings"
)

/*
Sample json Command

	{
	  "target" : "stripe",
	  "command_name": "create_customer",
	  "command_args": {
	    "company_id": "1",
	    "customer_uuid": "71507ee8-3787-4a22-9493-cdfb630b76f7"
	  }
	}
*/

const ()

type CommandsExecutor struct {
	db            *dal.Queries
	pgxConn       *pgx.Conn
	appRegion     string
	appEnv        string
	stripeHandler *stripe.CommandsHandler
	localHandler  *local.CommandsHandler
}

func NewCommandsExecutor(ctx context.Context, cfg *configs.Config, opts ...func(s *CommandsExecutor)) (*CommandsExecutor, error) {
	ce := &CommandsExecutor{}
	dbPassword, err := utils.GetParameterWithDecryption(cfg.DbPasswordStore)
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, dbPassword, strings.Split(cfg.DbUrl, ":")[0], cfg.DbPort, cfg.DbName)
	pgxConn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Error("Could not initialize CommandsExecutor: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	ce.pgxConn = pgxConn
	queries := dal.New(pgxConn)
	ce.db = queries
	ce.appEnv = cfg.Environment
	ce.appRegion = cfg.Region
	sh, err := stripe.NewCommandsHandler(ctx, cfg, queries, pgxConn)
	if err != nil {
		log.Errorf(" could not initialize stripe client.. %v", err)
		return ce, err
	}
	ce.stripeHandler = sh

	lh, err := local.NewCommandsHandler(ctx, cfg, queries, pgxConn)
	if err != nil {
		log.Errorf(" could not initialize local client.. %v", err)
		return ce, err
	}
	ce.localHandler = lh
	return ce, nil
}

func (ce *CommandsExecutor) Handle(lCtx context.Context, command entities.Command) (interface{}, error) {
	log.Infof("command: %v", command)
	account, err := ce.getPaliqCustomerAccount(lCtx, command.CommandArgs)
	if err != nil {
		return nil, err
	}
	ctx := context.WithValue(lCtx, commands.CustomerAccountCtxKey, account)
	switch command.Target {
	case commands.TargetStripe:
		return nil, ce.stripeHandler.Handle(ctx, command)
	case commands.TargetPaliq:
		return ce.localHandler.Handle(ctx, command)
	default:
		log.Infof("unknown command target %s", command.Target)
	}
	return nil, nil
}

func (ce *CommandsExecutor) getPaliqCustomerAccount(ctx context.Context, args map[string]string) (*dal.Account, error) {
	companyIDArg := args[commands.ArgCompanyID]
	customerUUIDArg := args[commands.ArgCustomerUUID]

	if companyIDArg == "" || customerUUIDArg == "" {
		return nil, errors.New(paliq_errors.ErrCommandExecutorInvalidArguments)
	}

	companyID, err := strconv.ParseInt(companyIDArg, 10, 64)
	if err != nil {
		return nil, errors.New(fmt.Sprintf(paliq_errors.ErrCommandExecutorInvalidCompanyId, companyIDArg))
	}

	customerUUID, err := uuid.Parse(customerUUIDArg)
	if err != nil {
		return nil, errors.New(fmt.Sprintf(paliq_errors.ErrCommandExecutorInvalidCustomerId, customerUUIDArg))
	}

	account, err := ce.db.GetAccount(ctx,
		dal.GetAccountParams{
			CompanyID: companyID,
			Uid:       uuid.NullUUID{Valid: true, UUID: customerUUID},
		},
	)

	if err != nil {
		log.Errorf(" could not load customer %s", customerUUIDArg)
		return nil, err
	}
	return &account, nil
}

func (ce *CommandsExecutor) ShutDown(ctx context.Context) {
	ce.pgxConn.Close(ctx)
}
