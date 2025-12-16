package controllers

import (
	"database/sql"
	"golang/dto"
	"golang/models"
	"golang/services"
	"golang/utils"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type EmployeeController struct {
	service services.EmployeeService
}

func NewEmployeeController(service services.EmployeeService) *EmployeeController {
	return &EmployeeController{service: service}
}

func (ctrl *EmployeeController) GetAll(c *fiber.Ctx) error {
	log.Printf("[INFO] Controller.GetAll - IP: %s", c.IP())

	employees, err := ctrl.service.GetAllEmployees()
	if err != nil {
		log.Printf("[ERROR] Controller.GetAll failed: %v", err)
		return utils.InternalErrorResponse(c)
	}

	return utils.SuccessResponse(c, fiber.Map{
		"employees": employees,
		"count":     len(employees),
	})
}

func (ctrl *EmployeeController) GetByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	log.Printf("[INFO] Controller.GetByID - ID: %s, IP: %s", idParam, c.IP())

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return utils.BadRequestResponse(c, "Invalid employee ID format")
	}

	employee, err := ctrl.service.GetEmployeeByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return utils.NotFoundResponse(c, "Employee")
		}
		return utils.InternalErrorResponse(c)
	}

	return utils.SuccessResponse(c, fiber.Map{
		"employee": employee,
	})
}

func (ctrl *EmployeeController) UpdateSalary(c *fiber.Ctx) error {
	log.Printf("[INFO] Controller.UpdateSalary - IP: %s", c.IP())

	var req dto.UpdateSalaryRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.BadRequestResponse(c, "Invalid request format")
	}

	// Validate
	if err := utils.ValidateID(req.ID); err != nil {
		return utils.BadRequestResponse(c, err.Error())
	}

	if err := utils.ValidateSalary(req.NewSalary); err != nil {
		return utils.BadRequestResponse(c, err.Error())
	}

	err := ctrl.service.UpdateEmployeeSalary(req.ID, req.NewSalary)
	if err != nil {
		if err == sql.ErrNoRows {
			return utils.NotFoundResponse(c, "Employee")
		}
		return utils.BadRequestResponse(c, err.Error())
	}

	return utils.SuccessWithMessage(c, "Salary updated successfully", fiber.Map{
		"id":     req.ID,
		"salary": req.NewSalary,
	})
}

func (ctrl *EmployeeController) Create(c *fiber.Ctx) error {
	log.Printf("[INFO] Controller.Create - IP: %s", c.IP())

	var req dto.CreateEmployeeRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.BadRequestResponse(c, "Invalid request format")
	}

	emp := &models.Employee{
		Ename:  req.Name,
		Job:    req.Job,
		DeptNo: req.DeptNo,
		Sal:    req.Salary,
	}

	err := ctrl.service.CreateEmployee(emp)
	if err != nil {
		return utils.BadRequestResponse(c, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(utils.Response{
		Success: true,
		Message: "Employee created successfully",
		Data:    emp,
	})
}

func (ctrl *EmployeeController) Delete(c *fiber.Ctx) error {
	idParam := c.Params("id")
	log.Printf("[INFO] Controller.Delete - ID: %s, IP: %s", idParam, c.IP())

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return utils.BadRequestResponse(c, "Invalid employee ID format")
	}

	err = ctrl.service.DeleteEmployee(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return utils.NotFoundResponse(c, "Employee")
		}
		return utils.InternalErrorResponse(c)
	}

	return utils.SuccessWithMessage(c, "Employee deleted successfully", nil)
}
