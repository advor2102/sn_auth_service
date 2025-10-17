package domain

import "time"

type Employee struct {
	ID           int       
	FullName     string    
	EmployeeName string    
	Password     string    
	Role         Role      
	CreatedAt    time.Time 
	UpdatedAt    time.Time 
}

type Role string

const (
	RoleUser  = "USER"
	RoleAdmin = "ADMIN"
)
