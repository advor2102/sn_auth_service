package dbstore

import (
	"database/sql"
	"errors"

	"github.com/advor2102/sn_auth_service/internal/errs"
)

func (e *EmpStorage) translateError(err error) error {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return errs.ErrNotFound
	default:
		return err
	}
}
