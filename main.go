package main

import (
	"golang/config"
	"golang/controllers"
	"golang/database"
	"golang/middleware"
	"golang/repositories"
	"golang/routes"
	"golang/services"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Load configuration
	if err := config.LoadConfig(); err != nil {
		log.Fatal("❌ Failed to load config:", err)
	}

	// Initialize database
	db, err := database.InitDB()
	if err != nil {
		log.Fatal("❌ Failed to connect to database:", err)
	}
	defer database.CloseDB()

	// Initialize layers (Dependency Injection)
	empRepo := repositories.NewEmployeeRepository(db)
	empService := services.NewEmployeeService(empRepo)
	empController := controllers.NewEmployeeController(empService)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "Employee Management API v1.0",
		ErrorHandler: middleware.ErrorHandler,
	})

	// Global Middleware
	app.Use(recover.New())
	app.Use(middleware.RecoverPanic())
	app.Use(middleware.CustomLogger())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":      "ok",
			"environment": config.AppConfig.AppEnv,
			"service":     "Employee Management API",
		})
	})

	// Setup routes
	routes.SetupRoutes(app, empController)

	// Start server in goroutine
	port := ":" + config.AppConfig.ServerPort
	go func() {
		log.Printf("🚀 Server starting on http://localhost%s", port)
		log.Printf("📝 Environment: %s", config.AppConfig.AppEnv)
		log.Printf("📚 API Docs: http://localhost%s/health", port)
		if err := app.Listen(port); err != nil {
			log.Fatal("❌ Failed to start server:", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")
	if err := app.Shutdown(); err != nil {
		log.Fatal("❌ Server forced to shutdown:", err)
	}

	log.Println("✅ Server exited gracefully")
}
