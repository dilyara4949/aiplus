package service

import (
	"aiplus/internal/model"
	"aiplus/internal/repository"
	"context"
	"github.com/google/uuid"
)

type Employee struct {
	repo repository.EmployeeRepository
}

func New(repo repository.EmployeeRepository) *Employee {
	return &Employee{repo: repo}
}

func (e *Employee) Create(ctx context.Context, req model.CreateEmployeeRequest) (*model.Employee, error) {
	employeeID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	employee := req.MapToModel(employeeID.String())

	err = e.repo.Create(ctx, employee)
	if err != nil {
		return nil, err
	}

	return &employee, nil
}

func (e *Employee) GetByID(ctx context.Context, id string) (*model.Employee, error) {
	return e.repo.GetByID(ctx, id)
}

func (e *Employee) GetList(ctx context.Context, page, pageSize int) ([]model.Employee, error) {
	return e.repo.GetList(ctx, page, pageSize)
}

func (e *Employee) Delete(ctx context.Context, id string) error {
	return e.repo.Delete(ctx, id)
}

func (e *Employee) Update(ctx context.Context, req model.UpdateEmployeeRequest, id string) (*model.Employee, error) {
	employee, err := e.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.FirstName != nil {
		employee.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		employee.LastName = *req.LastName
	}
	if req.MiddleName != nil {
		employee.MiddleName = *req.MiddleName
	}
	if req.City != nil {
		employee.City = *req.City
	}
	if req.Phone != nil {
		employee.Phone = *req.Phone
	}

	err = e.repo.Update(ctx, *employee)
	if err != nil {
		return nil, err
	}

	return employee, nil
}
