package authenticate

import (
	"context"
	"errors"

	"github.com/advor2102/sn_auth_service/internal/config"
	"github.com/advor2102/sn_auth_service/internal/domain"
	"github.com/advor2102/sn_auth_service/internal/errs"
	"github.com/advor2102/sn_auth_service/internal/port/driven"
	"github.com/advor2102/sn_auth_service/utils"
)

type UseCase struct {
	cfg        *config.Config
	empStorage driven.EmpStorage
}

func New(cfg *config.Config, empStorage driven.EmpStorage) *UseCase {
	return &UseCase{
		cfg:        cfg,
		empStorage: empStorage,
	}
}

func (e *UseCase) Authenticate(ctx context.Context, employee domain.Employee) (int, domain.Role, error) {
	empFromDB, err := e.empStorage.GetEmployeeByEmployeeName(ctx, employee.EmployeeName)
	if err != nil {
		if !errors.Is(err, errs.ErrNotFound) {
			return 0, "", errs.ErrEmployeeNotFound
		}

		return 0, "", err
	}

	employee.Password, err = utils.GenerateHash(employee.Password)
	if err != nil {
		return 0, "", err
	}

	if empFromDB.Password != employee.Password {
		return 0, "", errs.ErrIncorrectEmployeeNameOrPassword
	}

	return empFromDB.ID, empFromDB.Role, nil
}