package dbstore

import "github.com/jmoiron/sqlx"

type DBStore struct {
}

func New(db *sqlx.DB) *DBStore{
	return &DBStore{}
}