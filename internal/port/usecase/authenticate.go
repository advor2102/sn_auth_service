package usecase

import (
	"context"

	"github.com/advor2102/sn_auth_service/internal/domain"
)

type Authenticate interface {
	Authenticate(ctx context.Context, employee domain.Employee) (int, domain.Role, error)
}