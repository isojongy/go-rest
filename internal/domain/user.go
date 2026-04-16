package domain

import "time"

type User struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Phone      string    `json:"phone"`
	Role       string    `json:"role"`
	Age        int       `json:"age"`
	AvatarPath string    `json:"avatar_path,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateUserInput struct {
	Name  string `json:"name" binding:"required,min=3,max=100"`
	Email string `json:"email" binding:"required,email"`
	Phone string `json:"phone" binding:"required,e164_or_local"`
	Role  string `json:"role" binding:"required,oneof=admin member guest"`
	Age   int    `json:"age" binding:"required,gte=18,lte=120"`
}

type UpdateUserInput struct {
	Name  string `json:"name" binding:"required,min=3,max=100"`
	Phone string `json:"phone" binding:"required,e164_or_local"`
	Role  string `json:"role" binding:"required,oneof=admin member guest"`
	Age   int    `json:"age" binding:"required,gte=18,lte=120"`
}

type UserFilter struct {
	Role     string `form:"role" binding:"omitempty,oneof=admin member guest"`
	Search   string `form:"search" binding:"omitempty,max=100"`
	Page     int    `form:"page,default=1" binding:"omitempty,gte=1"`
	PageSize int    `form:"page_size,default=10" binding:"omitempty,gte=1,lte=100"`
}
