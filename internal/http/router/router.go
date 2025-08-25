package router

import (
	"byfood/internal/config"
	"byfood/internal/http/handlers"
	"byfood/internal/http/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func SetupRouter(cfg *config.Config, bookHandler *handlers.BookHandler) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
	})

	app.Use(middleware.Recovery())
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger())
	app.Use(middleware.CORS(cfg.CORS.Origins))

	app.Get("/healthz", healthCheck)

	api := app.Group(cfg.API.Prefix)

	books := api.Group("/books")
	books.Get("/", bookHandler.GetAll)
	books.Post("/", bookHandler.Create)
	books.Get("/:id", bookHandler.GetByID)
	books.Put("/:id", bookHandler.Update)
	books.Delete("/:id", bookHandler.Delete)

	app.Get("/docs/*", swagger.HandlerDefault)

	return app
}

func healthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ok",
	})
}

func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	requestID := c.Get("X-Request-ID")

	return c.Status(code).JSON(fiber.Map{
		"error": fiber.Map{
			"code":       "INTERNAL_ERROR",
			"message":    message,
			"request_id": requestID,
		},
	})
}
