package dbstore

import (
	"context"
	"os"
	"time"

	"github.com/advor2102/sn_auth_service/internal/domain"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog"
)

type EmpStorage struct {
	db *sqlx.DB
}

func NewEmpStorage(db *sqlx.DB) *EmpStorage {
	return &EmpStorage{db: db}
}

type Employee struct {
	ID           int       `db:"id"`
	FullName     string    `db:"full_name"`
	EmployeeName string    `db:"employee_name"`
	Password     string    `db:"password"`
	Role         string      `db:"role"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

func (e *Employee) ToDomain() *domain.Employee{
	return &domain.Employee{
		ID: e.ID,
		FullName: e.FullName,
		EmployeeName: e.EmployeeName,
		Password: e.Password,
		Role: domain.Role(e.Role),
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func (e *Employee) FromDomain(d domain.Employee) {
	e.ID = d.ID
	e.FullName = d.FullName
	e.EmployeeName = d.EmployeeName
	e.Password = d.Password
	e.Role = string(d.Role)
	e.CreatedAt = d.CreatedAt
	e.UpdatedAt = d.UpdatedAt
}

func (e *EmpStorage) CreateEmployee(ctx context.Context, employee domain.Employee) (err error) {
	var dbEmployee Employee
	dbEmployee.FromDomain(employee)

	logger := zerolog.New(os.Stdout).With().Timestamp().Str("func_name", "repository.CreateEmployee").Logger()

	_, err = e.db.ExecContext(ctx, `INSERT INTO employees(full_name, employee_name, password, role) 
						VALUES ($1, $2, $3, $4)`,
		dbEmployee.FullName,
		dbEmployee.EmployeeName,
		dbEmployee.Password,
		dbEmployee.Role)
	if err != nil {
		logger.Err(err).Msg("error inserting employee")
		return e.translateError(err)
	}
	return nil
}

func (e *EmpStorage) GetEmployeeByID(ctx context.Context, id int) (domain.Employee, error) {
	logger := zerolog.New(os.Stdout).With().Timestamp().Str("func_name", "repository.GetEmployeeByID").Logger()

	var dbEmployee Employee
	if err := e.db.GetContext(ctx, &dbEmployee, `
		SELECT id, full_name, employee_name, password, role, created_at, updated_at
		FROM employees
		WHERE id = $1`, id); err != nil {
		logger.Err(err).Msg("error selecting employee")
		return domain.Employee{}, e.translateError(err)
	}

	return *dbEmployee.ToDomain(), nil
}

func (e *EmpStorage) GetEmployeeByEmployeeName(ctx context.Context, employeeName string) (domain.Employee, error) {
	logger := zerolog.New(os.Stdout).With().Timestamp().Str("func_name", "repository.GetEmployeeByID").Logger()

	var dbEmployee Employee
	if err := e.db.GetContext(ctx, &dbEmployee, `
		SELECT id, full_name, employee_name, password, role, created_at, updated_at
		FROM employees
		WHERE employee_name = $1`, employeeName); err != nil {
		logger.Err(err).Msg("error selecting employee")
		return domain.Employee{}, e.translateError(err)
	}

	return *dbEmployee.ToDomain(), nil
}