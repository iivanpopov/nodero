package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Pool interface {
	Executor(ctx context.Context) DBTX
	WithinReadSnapshot(ctx context.Context, fn func(context.Context) error) error
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	MapError(err error) error
	OpTimeout() time.Duration
	Ping(ctx context.Context) error
	Close()
}
