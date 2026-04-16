package app

import (
	"context"
	"fmt"
	"os"
	"time"

	"go-rest/internal/config"
	mongodb "go-rest/internal/database/mongo"
	postgresdb "go-rest/internal/database/postgres"
	"go-rest/internal/handler"
	"go-rest/internal/logger"
	"go-rest/internal/repository"
	"go-rest/internal/service"
	customvalidator "go-rest/internal/validator"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(cfg.AppEnv)

	if err := customvalidator.Register(); err != nil {
		return fmt.Errorf("register custom validator: %w", err)
	}

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		return fmt.Errorf("create upload dir: %w", err)
	}

	postgresClient, err := postgresdb.New(cfg.Postgres)
	if err != nil {
		return err
	}
	defer func() {
		_ = postgresClient.Close()
	}()

	mongoClient, err := mongodb.New(cfg.Mongo)
	if err != nil {
		return err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mongoClient.Close(ctx)
	}()

	userRepo := repository.NewPostgresUserRepository(postgresClient.DB())
	auditRepo := repository.NewMongoAuditRepository(mongoClient)
	auditService := service.NewAuditService(auditRepo)
	userService := service.NewUserService(userRepo, cfg.UploadDir)
	userHandler := handler.NewUserHandler(userService)
	healthHandler := handler.NewHealthHandler(
		handler.HealthDependency{
			Name: "postgres",
			Check: func(ctx context.Context) error {
				return postgresClient.Ping(ctx)
			},
		},
		handler.HealthDependency{
			Name: "mongo",
			Check: func(ctx context.Context) error {
				return mongoClient.Ping(ctx)
			},
		},
	)

	router := newRouter(log, healthHandler, userHandler, auditService, cfg.MaxUploadMB<<20)
	address := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	log.Info().Str("address", address).Msg("starting HTTP server")
	return router.Run(address)
}
