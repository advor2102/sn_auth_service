package http

import (
	"errors"
	"net/http"

	"github.com/advor2102/sn_auth_service/internal/domain"
	"github.com/advor2102/sn_auth_service/internal/errs"
	"github.com/gin-gonic/gin"
)

type SignUpRequest struct {
	FullName     string `json:"full_name" db:"full_name"`
	EmployeeName string `json:"employee_name" db:"employee_name"`
	Password     string `json:"password" db:"password"`
}

// SignUp
// @Summary Create employee
// @Description Create new employee and add to database
// @Tags Auth
// @Consume json
// @Produce json
// @Param request_body body SignUpRequest true "new employee data"
// @Success 201 {object} CommonResponse
// @Failure 400 {object} CommonError
// @Failure 404 {object} CommonError
// @Failure 500 {object} CommonError
// @Router /auth/sign-up [post]
func (s *Server) SignUp(c *gin.Context) {
	var input SignUpRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		s.handleError(c, errors.Join(errs.ErrInvalidRequestBody, err))
		return
	}

	if err := s.uc.EmpCreator.CreateEmployee(c, domain.Employee{
		FullName:     input.FullName,
		EmployeeName: input.EmployeeName,
		Password:     input.Password,
	}); err != nil {
		s.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, CommonResponse{Message: "Employee created successfully"})
}