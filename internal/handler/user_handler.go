package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-rest/internal/domain"
	"go-rest/internal/service"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/users")
	users.GET("", h.ListUsers)
	users.POST("", h.CreateUser)
	users.GET("/:id", h.GetUser)
	users.PUT("/:id", h.UpdateUser)
	users.DELETE("/:id", h.DeleteUser)
	users.POST("/:id/avatar", h.UploadAvatar)
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	var filter domain.UserFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		_ = c.Error(domain.NewBadRequest("invalid query parameters", map[string]any{"error": err.Error()}))
		return
	}

	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.PageSize == 0 {
		filter.PageSize = 10
	}

	users, total, err := h.service.ListUsers(c.Request.Context(), filter)
	if err != nil {
		_ = c.Error(err)
		return
	}

	respondPaginated(c, http.StatusOK, users, gin.H{
		"page":      filter.Page,
		"page_size": filter.PageSize,
		"total":     total,
	})
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var input domain.CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		_ = c.Error(domain.NewBadRequest("invalid request body", map[string]any{"error": err.Error()}))
		return
	}

	user, err := h.service.CreateUser(c.Request.Context(), input)
	if err != nil {
		_ = c.Error(err)
		return
	}

	respondSuccess(c, http.StatusCreated, user)
}

func (h *UserHandler) GetUser(c *gin.Context) {
	user, err := h.service.GetUser(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	respondSuccess(c, http.StatusOK, user)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	var input domain.UpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		_ = c.Error(domain.NewBadRequest("invalid request body", map[string]any{"error": err.Error()}))
		return
	}

	user, err := h.service.UpdateUser(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		_ = c.Error(err)
		return
	}

	respondSuccess(c, http.StatusOK, user)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	if err := h.service.DeleteUser(c.Request.Context(), c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}

	respondSuccess(c, http.StatusOK, gin.H{"message": "user deleted"})
}

func (h *UserHandler) UploadAvatar(c *gin.Context) {
	file, err := c.FormFile("avatar")
	if err != nil {
		_ = c.Error(domain.NewBadRequest("avatar file is required", map[string]any{"error": err.Error()}))
		return
	}

	user, err := h.service.UploadAvatar(c.Request.Context(), c.Param("id"), file)
	if err != nil {
		_ = c.Error(err)
		return
	}

	respondSuccess(c, http.StatusOK, user)
}
