package utils

import (
	"errors"
	"regexp"
)

var (
	ErrInvalidID     = errors.New("invalid ID: must be greater than 0")
	ErrInvalidSalary = errors.New("invalid salary: must be greater than 0")
	ErrSalaryTooHigh = errors.New("salary exceeds maximum allowed (1,000,000)")
	ErrInvalidEmail  = errors.New("invalid email format")
	ErrEmptyString   = errors.New("value cannot be empty")
)

func ValidateID(id int) error {
	if id <= 0 {
		return ErrInvalidID
	}
	return nil
}

func ValidateSalary(salary float64) error {
	if salary <= 0 {
		return ErrInvalidSalary
	}
	if salary > 1000000 {
		return ErrSalaryTooHigh
	}
	return nil
}

func ValidateEmail(email string) error {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}

func ValidateNotEmpty(value string) error {
	if len(value) == 0 {
		return ErrEmptyString
	}
	return nil
}
