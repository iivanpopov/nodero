package tests

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"server/internal/core/repository/db/postgres"
)

const defaultTestDSN = "postgres://nodero_test:nodero_test@127.0.0.1:5434/nodero_test?sslmode=disable&TimeZone=UTC"

var testPool *postgres.Pool

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		dsn = defaultTestDSN
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, postgres.Config{DSN: dsn, MaxConns: 4})
	if err != nil {
		fmt.Fprintf(os.Stderr, "init test postgres pool: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "ping test postgres (start it with `docker compose up -d postgres-test` or set TEST_POSTGRES_DSN): %v\n", err)
		os.Exit(1)
	}

	if err := resetAndMigrateSchema(ctx, pool); err != nil {
		fmt.Fprintf(os.Stderr, "migrate test database: %v\n", err)
		os.Exit(1)
	}

	testPool = pool
	os.Exit(m.Run())
}

func resetAndMigrateSchema(ctx context.Context, pool *postgres.Pool) error {
	exec := pool.Executor(ctx)

	if _, err := exec.Exec(ctx, `DROP SCHEMA IF EXISTS public CASCADE; CREATE SCHEMA public;`); err != nil {
		return fmt.Errorf("reset public schema: %w", err)
	}

	pattern := filepath.Join("..", "migrations", "*.sql")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("glob migrations: %w", err)
	}
	if len(files) == 0 {
		return fmt.Errorf("no migrations found matching %s", pattern)
	}
	sort.Strings(files)

	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", file, err)
		}

		sqlText, err := extractGooseUp(string(raw))
		if err != nil {
			return fmt.Errorf("parse migration %s: %w", file, err)
		}

		if _, err := exec.Exec(ctx, sqlText); err != nil {
			return fmt.Errorf("apply migration %s: %w", file, err)
		}
	}

	return nil
}

func extractGooseUp(raw string) (string, error) {
	if _, after, ok := strings.Cut(raw, "-- +goose Up"); ok {
		raw = after
	}
	if before, _, ok := strings.Cut(raw, "-- +goose Down"); ok {
		raw = before
	}
	if strings.Contains(raw, "-- +goose ") {
		return "", fmt.Errorf("unsupported goose directive in migration; run migrations with goose instead")
	}
	return raw, nil
}
