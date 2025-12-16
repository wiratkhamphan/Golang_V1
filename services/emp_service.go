package services

import (
	"database/sql"
	"errors"
	"golang/models"
	"golang/repositories"
	"log"
)

type EmployeeService interface {
	GetAllEmployees() ([]models.Employee, error)
	GetEmployeeByID(id int) (*models.Employee, error)
	UpdateEmployeeSalary(id int, salary float64) error
	CreateEmployee(emp *models.Employee) error
	DeleteEmployee(id int) error
}

type employeeService struct {
	repo repositories.EmployeeRepository
}

func NewEmployeeService(repo repositories.EmployeeRepository) EmployeeService {
	return &employeeService{repo: repo}
}

func (s *employeeService) GetAllEmployees() ([]models.Employee, error) {
	log.Printf("[INFO] Service.GetAllEmployees called")

	employees, err := s.repo.GetAll()
	if err != nil {
		log.Printf("[ERROR] Service.GetAllEmployees failed: %v", err)
		return nil, err
	}

	if len(employees) == 0 {
		log.Printf("[WARN] Service.GetAllEmployees: no employees found")
	}

	return employees, nil
}

func (s *employeeService) GetEmployeeByID(id int) (*models.Employee, error) {
	log.Printf("[INFO] Service.GetEmployeeByID called for ID: %d", id)

	if id <= 0 {
		log.Printf("[WARN] Service.GetEmployeeByID: invalid ID %d", id)
		return nil, errors.New("invalid employee ID")
	}

	employee, err := s.repo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("[WARN] Service.GetEmployeeByID: employee %d not found", id)
			return nil, err
		}
		log.Printf("[ERROR] Service.GetEmployeeByID failed: %v", err)
		return nil, err
	}

	return employee, nil
}

func (s *employeeService) UpdateEmployeeSalary(id int, salary float64) error {
	log.Printf("[INFO] Service.UpdateEmployeeSalary called for ID: %d, Salary: %.2f", id, salary)

	if id <= 0 {
		return errors.New("invalid employee ID")
	}

	if salary <= 0 {
		return errors.New("salary must be greater than 0")
	}

	if salary > 1000000 {
		return errors.New("salary exceeds maximum allowed (1,000,000)")
	}

	err := s.repo.UpdateSalary(id, salary)
	if err != nil {
		log.Printf("[ERROR] Service.UpdateEmployeeSalary failed: %v", err)
		return err
	}

	log.Printf("[INFO] Service.UpdateEmployeeSalary: successfully updated employee %d", id)
	return nil
}

func (s *employeeService) CreateEmployee(emp *models.Employee) error {
	log.Printf("[INFO] Service.CreateEmployee called for: %s", emp.Ename)

	if emp.ID <= 0 {
		return errors.New("invalid employee ID")
	}

	if emp.Ename == "" {
		return errors.New("employee name is required")
	}

	if emp.Sal <= 0 {
		return errors.New("salary must be greater than 0")
	}

	err := s.repo.Create(emp)
	if err != nil {
		log.Printf("[ERROR] Service.CreateEmployee failed: %v", err)
		return err
	}

	log.Printf("[INFO] Service.CreateEmployee: successfully created employee %d", emp.ID)
	return nil
}

func (s *employeeService) DeleteEmployee(id int) error {
	log.Printf("[INFO] Service.DeleteEmployee called for ID: %d", id)

	if id <= 0 {
		return errors.New("invalid employee ID")
	}

	err := s.repo.Delete(id)
	if err != nil {
		log.Printf("[ERROR] Service.DeleteEmployee failed: %v", err)
		return err
	}

	log.Printf("[INFO] Service.DeleteEmployee: successfully deleted employee %d", id)
	return nil
}
