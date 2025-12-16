package routes

import (
	"golang/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, empCtrl *controllers.EmployeeController) {
	// API v1 group
	api := app.Group("/api/v1")

	// Employee routes
	employees := api.Group("/employees")
	employees.Get("/", empCtrl.GetAll)
	employees.Get("/:id", empCtrl.GetByID)
	employees.Post("/", empCtrl.Create)
	employees.Put("/salary", empCtrl.UpdateSalary)
	employees.Delete("/:id", empCtrl.Delete)
}
