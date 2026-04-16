package repository

import (
	"context"
	"strings"
	"sync"
	"time"

	"go-rest/internal/domain"
)

type UserRepository interface {
	List(context.Context, domain.UserFilter) ([]domain.User, int, error)
	Create(context.Context, domain.User) (domain.User, error)
	GetByID(context.Context, string) (domain.User, error)
	GetByEmail(context.Context, string) (domain.User, error)
	Update(context.Context, domain.User) (domain.User, error)
	Delete(context.Context, string) error
	UpdateAvatar(context.Context, string, string) (domain.User, error)
}

type InMemoryUserRepository struct {
	mu    sync.RWMutex
	users map[string]domain.User
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users: map[string]domain.User{},
	}
}

func (r *InMemoryUserRepository) List(_ context.Context, filter domain.UserFilter) ([]domain.User, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.PageSize == 0 {
		filter.PageSize = 10
	}

	filtered := make([]domain.User, 0)
	for _, user := range r.users {
		if filter.Role != "" && user.Role != filter.Role {
			continue
		}

		if filter.Search != "" {
			search := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(user.Name), search) && !strings.Contains(strings.ToLower(user.Email), search) {
				continue
			}
		}

		filtered = append(filtered, user)
	}

	total := len(filtered)
	start := (filter.Page - 1) * filter.PageSize
	if start >= total {
		return []domain.User{}, total, nil
	}

	end := start + filter.PageSize
	if end > total {
		end = total
	}

	return filtered[start:end], total, nil
}

func (r *InMemoryUserRepository) Create(_ context.Context, user domain.User) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	user.CreatedAt = time.Now().UTC()
	user.UpdatedAt = user.CreatedAt
	r.users[user.ID] = user
	return user, nil
}

func (r *InMemoryUserRepository) GetByID(_ context.Context, id string) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.NewNotFound("user not found")
	}

	return user, nil
}

func (r *InMemoryUserRepository) GetByEmail(_ context.Context, email string) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.users {
		if strings.EqualFold(user.Email, email) {
			return user, nil
		}
	}

	return domain.User{}, domain.NewNotFound("user not found")
}

func (r *InMemoryUserRepository) Update(_ context.Context, user domain.User) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	current, ok := r.users[user.ID]
	if !ok {
		return domain.User{}, domain.NewNotFound("user not found")
	}

	user.Email = current.Email
	user.AvatarPath = current.AvatarPath
	user.CreatedAt = current.CreatedAt
	user.UpdatedAt = time.Now().UTC()
	r.users[user.ID] = user
	return user, nil
}

func (r *InMemoryUserRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.users[id]; !ok {
		return domain.NewNotFound("user not found")
	}

	delete(r.users, id)
	return nil
}

func (r *InMemoryUserRepository) UpdateAvatar(_ context.Context, id string, avatarPath string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.NewNotFound("user not found")
	}

	user.AvatarPath = avatarPath
	user.UpdatedAt = time.Now().UTC()
	r.users[id] = user
	return user, nil
}
