package tsdb

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

type PoolingClient struct {
	pool *pgxpool.Pool
}

// NewPoolingClient creates a pooling connection client.
func NewPoolingClient(ctx context.Context, host, username, password, port, db string) (*PoolingClient, error) {
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", host, username, password, port, db)
	pool, err := pgxpool.Connect(ctx, connStr)
	if err != nil {
		return nil, err
	}
	poolingClient := &PoolingClient{pool: pool}
	return poolingClient, nil
}
