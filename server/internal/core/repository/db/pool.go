package db

import (
	"context"
	"database/sql"
	"time"
)

type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type Pool interface {
	Executor(ctx context.Context) DBTX
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	MapError(err error) error
	OpTimeout() time.Duration
	Ping(ctx context.Context) error
	Close() error
}
