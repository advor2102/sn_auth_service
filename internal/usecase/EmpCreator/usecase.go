package empcreator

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

func New(cfg *config.Config, empStorage driven.EmpStorage) *UseCase{
	return &UseCase{
		cfg: cfg,
		empStorage: empStorage,
	}
}

func (e *UseCase) CreateEmployee(ctx context.Context, employee domain.Employee) (err error) {
	_, err = e.empStorage.GetEmployeeByEmployeeName(ctx, employee.EmployeeName)
	if err != nil {
		if !errors.Is(err, errs.ErrNotFound) {
			return err
		}
	} else {
		return errs.ErrEmployeeNameAlreadyExist
	}

	employee.Password, err = utils.GenerateHash(employee.Password)
	if err != nil {
		return err
	}

	employee.Role = domain.RoleUser

	if err = e.empStorage.CreateEmployee(ctx, employee); err != nil {
		return err
	}

	return nil
}