package local

import (
	"context"
	"github.com/jackc/pgx/v4"
	log "github.com/sirupsen/logrus"
	"paliq-usage/configs"
	"paliq-usage/internal/pkg/commands"
	"paliq-usage/internal/pkg/dal"
	"paliq-usage/internal/pkg/entities"
)

type CommandsHandler struct {
	db        *dal.Queries
	pgxConn   *pgx.Conn
	appRegion string
	appEnv    string
}

func NewCommandsHandler(ctx context.Context, cfg *configs.Config, db *dal.Queries, pgxConn *pgx.Conn) (*CommandsHandler, error) {
	c := &CommandsHandler{}
	c.appEnv = cfg.Environment
	c.appRegion = cfg.Region
	c.db = db
	c.pgxConn = pgxConn
	return c, nil
}

func (ch *CommandsHandler) Handle(ctx context.Context, command entities.Command) (interface{}, error) {
	switch command.CommandName {
	case commands.AddCredit:
		return nil, ch.addCredit(ctx, command.CommandArgs)
	case commands.CreateCreditInvoice:
		return ch.createCreditInvoice(ctx, command.CommandArgs)
	default:
		log.Infof("unknown command %s", command.CommandName)
	}
	return nil, nil
}
