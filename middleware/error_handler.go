package middleware

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code"`
}

func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	log.Printf("[ERROR] %s %s - %d - %v", c.Method(), c.Path(), code, err)

	return c.Status(code).JSON(ErrorResponse{
		Success: false,
		Error:   "Request failed",
		Message: err.Error(),
		Code:    code,
	})
}

func RecoverPanic() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[PANIC] %s %s - Recovered: %v", c.Method(), c.Path(), r)
				c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
					Success: false,
					Error:   "Internal server error",
					Message: "An unexpected error occurred",
					Code:    fiber.StatusInternalServerError,
				})
			}
		}()
		return c.Next()
	}
}
