package handler

import "github.com/gin-gonic/gin"

type successResponse struct {
	Data any `json:"data"`
}

type paginatedResponse struct {
	Data any `json:"data"`
	Meta any `json:"meta"`
}

func respondSuccess(c *gin.Context, status int, data any) {
	c.JSON(status, successResponse{Data: data})
}

func respondPaginated(c *gin.Context, status int, data any, meta any) {
	c.JSON(status, paginatedResponse{Data: data, Meta: meta})
}
