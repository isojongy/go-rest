package app

import (
	"fmt"
	"os"

	"go-rest/internal/config"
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

	userRepo := repository.NewInMemoryUserRepository()
	userService := service.NewUserService(userRepo, cfg.UploadDir)
	userHandler := handler.NewUserHandler(userService)

	router := newRouter(log, userHandler, cfg.MaxUploadMB<<20)
	address := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	log.Info().Str("address", address).Msg("starting HTTP server")
	return router.Run(address)
}
