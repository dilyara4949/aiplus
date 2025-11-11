package repository

import (
	"aiplus/internal/model"
	"context"
	"fmt"
	"gorm.io/gorm"
)

type EmployeeRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) EmployeeRepository {
	return EmployeeRepository{db: db}
}

func (e *EmployeeRepository) Create(ctx context.Context, employee model.Employee) error {
	if err := e.db.WithContext(ctx).Create(&employee).Error; err != nil {
		return err
	}

	return nil
}

func (e *EmployeeRepository) GetByID(ctx context.Context, id string) (*model.Employee, error) {
	var employee model.Employee
	if err := e.db.WithContext(ctx).Where("id = ?", id).First(&employee).Error; err != nil {
		return nil, err
	}

	return &employee, nil
}

func (e *EmployeeRepository) Update(ctx context.Context, employee model.Employee) error {
	if err := e.db.WithContext(ctx).Save(&employee).Error; err != nil {
		return err
	}

	return nil
}

func (e *EmployeeRepository) Delete(ctx context.Context, id string) error {
	res := e.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Employee{})
	if res.Error != nil {
		return res.Error
	}

	if res.RowsAffected == 0 {
		return fmt.Errorf("employee not found")
	}

	return nil
}

func (e *EmployeeRepository) GetList(ctx context.Context, page, pageSize int) ([]model.Employee, error) {
	employees := make([]model.Employee, 0)

	offset := (page - 1) * pageSize

	if err := e.db.WithContext(ctx).Limit(pageSize).Offset(offset).Find(&employees).Error; err != nil {
		return nil, err
	}

	return employees, nil
}
