package model

func (c CreateEmployeeRequest) MapToModel(id string) Employee {
	return Employee{
		ID:         id,
		FirstName:  c.FirstName,
		LastName:   c.LastName,
		MiddleName: c.MiddleName,
		City:       c.City,
		Phone:      c.Phone,
	}
}
