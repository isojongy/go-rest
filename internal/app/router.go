package app

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"go-rest/internal/handler"
	"go-rest/internal/middleware"
)

func newRouter(logger zerolog.Logger, healthHandler *handler.HealthHandler, userHandler *handler.UserHandler, auditRecorder middleware.AuditRecorder, maxUploadBytes int64) *gin.Engine {
	router := gin.New()
	router.MaxMultipartMemory = maxUploadBytes

	router.Use(gin.Logger())
	router.Use(middleware.RequestID())
	router.Use(middleware.RequestLogger(logger))
	router.Use(middleware.Recovery(logger))
	router.Use(middleware.AuditLogger(logger, auditRecorder))
	router.Use(middleware.ErrorHandler(logger))

	healthHandler.RegisterRoutes(router)

	v1 := router.Group("/api/v1")
	userHandler.RegisterRoutes(v1)

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": gin.H{
				"code":    "NOT_FOUND",
				"message": "route not found",
			},
		})
	})

	return router
}
