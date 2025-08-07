package utils

import (
	"context"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
	log "github.com/sirupsen/logrus"
)

const (
	NoRowsInResultSet = "no rows in result set"
)

type qLogger struct {
}

func (l *qLogger) Log(ctx context.Context, level pgx.LogLevel, msg string, data map[string]interface{}) {
	if level == pgx.LogLevelInfo && msg == "Query" {
		log.Infof("SQL:\n%s\nARGS:%v\n", data["sql"], data["args"])
	}
}

func GetPgxLoggingConn(ctx context.Context, connStr string) (*pgx.Conn, error) {
	pgxConfig, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		log.Error("Could not initialize API: : Failed Creating config for Postgres App DB", err)
		return nil, err
	}
	pgxConfig.ConnConfig.Logger = &qLogger{}
	pgxConn, err := pgx.ConnectConfig(ctx, pgxConfig.ConnConfig)
	if err != nil {
		log.Error("Could not initialize  API: : Failed connecting to Postgres App DB", err)
		return nil, err
	}
	return pgxConn, nil
}
