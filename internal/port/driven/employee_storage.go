package driven

import (
	"context"

	"github.com/advor2102/sn_auth_service/internal/domain"
)

type EmpStorage interface {
	CreateEmployee(ctx context.Context, employee domain.Employee) (err error)
	GetEmployeeByID(ctx context.Context, id int) (domain.Employee, error)
	GetEmployeeByEmployeeName(ctx context.Context, employeeName string) (domain.Employee, error)
}