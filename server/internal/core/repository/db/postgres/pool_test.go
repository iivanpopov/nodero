package postgres

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestWithinReadSnapshot(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, Config{DSN: dsn, MaxConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	// Allocate a transaction ID on a second connection after the snapshot was taken.
	// Its commit must only become visible to reads outside the snapshot.
	var xid string
	const visible = "SELECT pg_visible_in_snapshot($1::text::xid8, pg_current_snapshot())"
	err = pool.WithinReadSnapshot(ctx, func(txCtx context.Context) error {
		var readOnly bool
		if err := pool.Executor(txCtx).QueryRow(txCtx, "SELECT current_setting('transaction_read_only')::boolean, pg_current_snapshot()::text").Scan(&readOnly, nil); err != nil {
			return err
		}
		if !readOnly {
			return fmt.Errorf("expected a read-only transaction")
		}
		if err := pool.Executor(ctx).QueryRow(ctx, "SELECT pg_current_xact_id()::text").Scan(&xid); err != nil {
			return err
		}
		var seen bool
		if err := pool.Executor(txCtx).QueryRow(txCtx, visible, xid).Scan(&seen); err != nil {
			return err
		}
		if seen {
			return fmt.Errorf("second query saw a concurrent commit")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var seen bool
	if err := pool.Executor(ctx).QueryRow(ctx, visible, xid).Scan(&seen); err != nil {
		t.Fatal(err)
	}
	if !seen {
		t.Fatal("fresh query missed the commit")
	}
}
