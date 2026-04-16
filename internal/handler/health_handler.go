package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthDependency struct {
	Name  string
	Check func(context.Context) error
}

type HealthHandler struct {
	dependencies []HealthDependency
}

func NewHealthHandler(dependencies ...HealthDependency) *HealthHandler {
	return &HealthHandler{dependencies: dependencies}
}

func (h *HealthHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", h.GetHealth)
}

func (h *HealthHandler) GetHealth(c *gin.Context) {
	dependencies := gin.H{}
	statusCode := http.StatusOK
	overallStatus := "ok"

	for _, dependency := range h.dependencies {
		if dependency.Check == nil {
			dependencies[dependency.Name] = gin.H{"status": "unknown"}
			continue
		}

		if err := dependency.Check(c.Request.Context()); err != nil {
			statusCode = http.StatusServiceUnavailable
			overallStatus = "degraded"
			dependencies[dependency.Name] = gin.H{
				"status": "down",
				"error":  err.Error(),
			}
			continue
		}

		dependencies[dependency.Name] = gin.H{"status": "up"}
	}

	c.JSON(statusCode, gin.H{
		"status":       overallStatus,
		"dependencies": dependencies,
	})
}
