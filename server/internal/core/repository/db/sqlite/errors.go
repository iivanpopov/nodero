package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"server/internal/core/repository/db"

	moderncsqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func (p *Pool) MapError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: %v", db.ErrNoRows, err)
	}

	if sqliteError, ok := errors.AsType[*moderncsqlite.Error](err); ok {
		switch sqliteError.Code() {
		case sqlite3.SQLITE_CONSTRAINT_UNIQUE, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
			return fmt.Errorf("%w: %v", db.ErrDuplicateEntry, err)
		case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY:
			return fmt.Errorf("%w: %v", db.ErrViolatesForeignKey, err)
		}
	}

	return err
}
