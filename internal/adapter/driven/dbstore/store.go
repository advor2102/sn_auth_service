package dbstore

import "github.com/jmoiron/sqlx"

type DBStore struct {
	EmpStorage *EmpStorage
}

func New(db *sqlx.DB) *DBStore{
	return &DBStore{
		EmpStorage: NewEmpStorage(db),
	}
}