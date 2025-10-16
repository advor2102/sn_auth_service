package usecase

import (
	"github.com/advor2102/sn_auth_service/internal/adapter/driven/dbstore"
	"github.com/advor2102/sn_auth_service/internal/config"
)

type UseCases struct {
}

func New(cfg config.Config, store *dbstore.DBStore) *UseCases{
	return &UseCases{}
}