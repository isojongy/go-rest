package service

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"go-rest/internal/domain"
	"go-rest/internal/repository"
)

type UserService interface {
	ListUsers(context.Context, domain.UserFilter) ([]domain.User, int, error)
	CreateUser(context.Context, domain.CreateUserInput) (domain.User, error)
	GetUser(context.Context, string) (domain.User, error)
	UpdateUser(context.Context, string, domain.UpdateUserInput) (domain.User, error)
	DeleteUser(context.Context, string) error
	UploadAvatar(context.Context, string, *multipart.FileHeader) (domain.User, error)
}

type userService struct {
	repo      repository.UserRepository
	uploadDir string
}

func NewUserService(repo repository.UserRepository, uploadDir string) UserService {
	return &userService{repo: repo, uploadDir: uploadDir}
}

func (s *userService) ListUsers(ctx context.Context, filter domain.UserFilter) ([]domain.User, int, error) {
	return s.repo.List(ctx, filter)
}

func (s *userService) CreateUser(ctx context.Context, input domain.CreateUserInput) (domain.User, error) {
	if existing, err := s.repo.GetByEmail(ctx, input.Email); err == nil && existing.ID != "" {
		return domain.User{}, domain.NewConflict("email already exists")
	} else if err != nil {
		var appErr *domain.AppError
		if !errors.As(err, &appErr) || appErr.Status != 404 {
			return domain.User{}, err
		}
	}

	user := domain.User{
		ID:    uuid.NewString(),
		Name:  strings.TrimSpace(input.Name),
		Email: strings.TrimSpace(strings.ToLower(input.Email)),
		Phone: strings.TrimSpace(input.Phone),
		Role:  input.Role,
		Age:   input.Age,
	}

	return s.repo.Create(ctx, user)
}

func (s *userService) GetUser(ctx context.Context, id string) (domain.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *userService) UpdateUser(ctx context.Context, id string, input domain.UpdateUserInput) (domain.User, error) {
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.User{}, err
	}

	current.Name = strings.TrimSpace(input.Name)
	current.Phone = strings.TrimSpace(input.Phone)
	current.Role = input.Role
	current.Age = input.Age

	return s.repo.Update(ctx, current)
}

func (s *userService) DeleteUser(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *userService) UploadAvatar(ctx context.Context, id string, file *multipart.FileHeader) (domain.User, error) {
	if file == nil {
		return domain.User{}, domain.NewBadRequest("avatar file is required", nil)
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		return domain.User{}, domain.NewBadRequest("unsupported avatar file type", map[string]any{"allowed": []string{".jpg", ".jpeg", ".png", ".webp"}})
	}

	if err := os.MkdirAll(s.uploadDir, 0o755); err != nil {
		return domain.User{}, fmt.Errorf("create upload dir: %w", err)
	}

	filename := fmt.Sprintf("%s%s", uuid.NewString(), ext)
	dst := filepath.Join(s.uploadDir, filename)

	src, err := file.Open()
	if err != nil {
		return domain.User{}, fmt.Errorf("open uploaded file: %w", err)
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return domain.User{}, fmt.Errorf("create avatar file: %w", err)
	}
	defer out.Close()

	if _, err := out.ReadFrom(src); err != nil {
		return domain.User{}, fmt.Errorf("save avatar file: %w", err)
	}

	return s.repo.UpdateAvatar(ctx, id, dst)
}
