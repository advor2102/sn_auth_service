package usecase

import (
	"github.com/advor2102/sn_auth_service/internal/adapter/driven/dbstore"
	"github.com/advor2102/sn_auth_service/internal/config"
	"github.com/advor2102/sn_auth_service/internal/port/usecase"
	empcreator "github.com/advor2102/sn_auth_service/internal/usecase/EmpCreator"
)

type UseCases struct {
	EmpCreator usecase.EmpCreator
}

func New(cfg config.Config, store *dbstore.DBStore) *UseCases{
	return &UseCases{
		EmpCreator: empcreator.New(&cfg, store.EmpStorage),
	}
}