package postgres

import (
	"errors"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/repository/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	pgErrUniqueViolation         = "23505"
	pgErrForeignKeyViolation     = "23503"
	pgErrStringDataRightTruncate = "22001"
	pgErrInvalidEncoding         = "22021"
	pgErrUnsupportedUnicode      = "22P05"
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
		case pgErrStringDataRightTruncate:
			return fmt.Errorf("%w: text exceeds maximum length", apperr.ErrInvalidArgument)
		case pgErrInvalidEncoding, pgErrUnsupportedUnicode:
			return fmt.Errorf("%w: text contains an unsupported character", apperr.ErrInvalidArgument)
		}
	}

	return err
}
