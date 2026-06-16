package routes

import (
	"github.com/bhaskarchand/user-api/internal/handler"
	"github.com/bhaskarchand/user-api/internal/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"go.uber.org/zap"
)

func Register(app *fiber.App, userHandler *handler.UserHandler, log *zap.Logger) {
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger(log))

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))

	api := app.Group("/api/v1")

	users := api.Group("/users")
	users.Post("/", userHandler.CreateUser)
	users.Get("/:id", userHandler.GetUserById)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)
	users.Get("/", userHandler.GetUsers)
}
