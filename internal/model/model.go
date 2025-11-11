package model

import (
	"errors"
	"regexp"
)

type Employee struct {
	ID         string `json:"id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	MiddleName string `json:"middle_name"`
	City       string `json:"city"`
	Phone      string `json:"phone"`
}

type UpdateEmployeeRequest struct {
	FirstName  *string `json:"first_name,omitempty" example:"Firstname"`
	LastName   *string `json:"last_name,omitempty" example:"Lastname"`
	MiddleName *string `json:"middle_name,omitempty" example:"Middlename"`
	City       *string `json:"city,omitempty" example:"Almaty"`
	Phone      *string `json:"phone,omitempty" example:"+77007007070 or 87007007070"`
}

type CreateEmployeeRequest struct {
	FirstName  string `json:"first_name,required" example:"Firstname"`
	LastName   string `json:"last_name,required" example:"Lastname"`
	MiddleName string `json:"middle_name,required" example:"Middlename"`
	City       string `json:"city,required" example:"Almaty"`
	Phone      string `json:"phone,required" example:"+77007007070 or 87007007070"`
}

func (c CreateEmployeeRequest) Validate() error {
	if c.FirstName == "" || c.LastName == "" || c.MiddleName == "" || c.City == "" || c.Phone == "" {
		return errors.New("required fields are missing")
	}

	if err := ValidPhone(c.Phone); err != nil {
		return err
	}

	return nil
}

func ValidPhone(phone string) error {
	re := regexp.MustCompile(`^(8\d{10}|\+7\d{10})$`)
	if re.MatchString(phone) != true {
		return errors.New("invalid phone format")
	}

	return nil
}
