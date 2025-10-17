package usecase

import (
	"context"

	"github.com/advor2102/sn_auth_service/internal/domain"
)

type EmpCreator interface {
	CreateEmployee(ctx context.Context, employee domain.Employee) (err error)
}