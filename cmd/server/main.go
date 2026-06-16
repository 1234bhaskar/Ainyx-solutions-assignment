package main

import (
	"log"

	"github.com/bhaskarchand/user-api/config"
	"github.com/bhaskarchand/user-api/db/sqlc"
	"github.com/bhaskarchand/user-api/internal/handler"
	"github.com/bhaskarchand/user-api/internal/logger"
	"github.com/bhaskarchand/user-api/internal/repository"
	"github.com/bhaskarchand/user-api/internal/routes"
	"github.com/bhaskarchand/user-api/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	appLogger, err := logger.New()
	if err != nil {
		log.Fatalf("failed to initialise logger: %v", err)
	}
	defer appLogger.Sync()

	cfg, err := config.Load()
	if err != nil {
		appLogger.Fatal("failed to load config", zap.Error(err))
	}

	db, err := config.OpenDB(cfg.DatabaseURL)
	if err != nil {
		appLogger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	appLogger.Info("database connection established")

	queries := sqlc.New(db)
	userRepo := repository.NewUserRepository(queries)
	userSvc := service.NewUserService(userRepo, appLogger)
	userHandler := handler.NewUserHandler(userSvc, appLogger)

	app := fiber.New(fiber.Config{
		AppName: "User API v1",
	})

	routes.Register(app, userHandler, appLogger)

	//Start the server
	addr := ":" + cfg.AppPort
	appLogger.Info("starting server", zap.String("address", addr))

	if err := app.Listen(addr); err != nil {
		appLogger.Fatal("server exited with error", zap.Error(err))
	}
}
