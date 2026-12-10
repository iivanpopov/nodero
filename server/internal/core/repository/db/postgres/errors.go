package postgres

import (
	"errors"
	"fmt"

	"server/internal/core/repository/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	pgErrUniqueViolation     = "23505"
	pgErrForeignKeyViolation = "23503"
)

func (p *Pool) MapError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %v", db.ErrNoRows, err)
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case pgErrUniqueViolation:
			return fmt.Errorf("%w: %v", db.ErrDuplicateEntry, err)
		case pgErrForeignKeyViolation:
			return fmt.Errorf("%w: %v", db.ErrViolatesForeignKey, err)
		}
	}

	return err
}
