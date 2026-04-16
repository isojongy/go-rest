package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"go-rest/internal/domain"
)

type PostgresUserRepository struct {
	db *sqlx.DB
}

type userRow struct {
	ID         string         `db:"id"`
	Name       string         `db:"name"`
	Email      string         `db:"email"`
	Phone      string         `db:"phone"`
	Role       string         `db:"role"`
	Age        int            `db:"age"`
	AvatarPath sql.NullString `db:"avatar_path"`
	CreatedAt  sql.NullTime   `db:"created_at"`
	UpdatedAt  sql.NullTime   `db:"updated_at"`
}

func NewPostgresUserRepository(db *sqlx.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) List(ctx context.Context, filter domain.UserFilter) ([]domain.User, int, error) {
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.PageSize == 0 {
		filter.PageSize = 10
	}

	conditions := make([]string, 0, 2)
	args := make([]any, 0, 4)
	position := 1

	if filter.Role != "" {
		conditions = append(conditions, fmt.Sprintf("role = $%d", position))
		args = append(args, filter.Role)
		position++
	}

	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR email ILIKE $%d)", position, position+1))
		search := "%" + strings.TrimSpace(filter.Search) + "%"
		args = append(args, search, search)
		position += 2
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := "SELECT COUNT(*) FROM users" + whereClause
	var total int
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	selectQuery := "SELECT id, name, email, phone, role, age, avatar_path, created_at, updated_at FROM users" +
		whereClause +
		fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", position, position+1)
	selectArgs := append(append([]any{}, args...), filter.PageSize, (filter.Page-1)*filter.PageSize)

	rows := make([]userRow, 0)
	if err := r.db.SelectContext(ctx, &rows, selectQuery, selectArgs...); err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}

	users := make([]domain.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toDomainUser(row))
	}

	return users, total, nil
}

func (r *PostgresUserRepository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	query := `
INSERT INTO users (id, name, email, phone, role, age, avatar_path)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, name, email, phone, role, age, avatar_path, created_at, updated_at`

	var row userRow
	if err := r.db.GetContext(ctx, &row, query, user.ID, user.Name, user.Email, user.Phone, user.Role, user.Age, nullableString(user.AvatarPath)); err != nil {
		return domain.User{}, translatePostgresError(err)
	}

	return toDomainUser(row), nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (domain.User, error) {
	row, err := r.getOne(ctx, "SELECT id, name, email, phone, role, age, avatar_path, created_at, updated_at FROM users WHERE id = $1", id)
	if err != nil {
		return domain.User{}, err
	}

	return toDomainUser(row), nil
}

func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	row, err := r.getOne(ctx, "SELECT id, name, email, phone, role, age, avatar_path, created_at, updated_at FROM users WHERE email = $1", email)
	if err != nil {
		return domain.User{}, err
	}

	return toDomainUser(row), nil
}

func (r *PostgresUserRepository) Update(ctx context.Context, user domain.User) (domain.User, error) {
	query := `
UPDATE users
SET name = $2, phone = $3, role = $4, age = $5, updated_at = NOW()
WHERE id = $1
RETURNING id, name, email, phone, role, age, avatar_path, created_at, updated_at`

	var row userRow
	if err := r.db.GetContext(ctx, &row, query, user.ID, user.Name, user.Phone, user.Role, user.Age); err != nil {
		return domain.User{}, translatePostgresError(err)
	}

	return toDomainUser(row), nil
}

func (r *PostgresUserRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete user rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return domain.NewNotFound("user not found")
	}

	return nil
}

func (r *PostgresUserRepository) UpdateAvatar(ctx context.Context, id string, avatarPath string) (domain.User, error) {
	query := `
UPDATE users
SET avatar_path = $2, updated_at = NOW()
WHERE id = $1
RETURNING id, name, email, phone, role, age, avatar_path, created_at, updated_at`

	var row userRow
	if err := r.db.GetContext(ctx, &row, query, id, nullableString(avatarPath)); err != nil {
		return domain.User{}, translatePostgresError(err)
	}

	return toDomainUser(row), nil
}

func (r *PostgresUserRepository) getOne(ctx context.Context, query string, arg any) (userRow, error) {
	var row userRow
	if err := r.db.GetContext(ctx, &row, query, arg); err != nil {
		return userRow{}, translatePostgresError(err)
	}

	return row, nil
}

func translatePostgresError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NewNotFound("user not found")
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		return domain.NewConflict("email already exists")
	}

	return err
}

func nullableString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return value
}

func toDomainUser(row userRow) domain.User {
	user := domain.User{
		ID:    row.ID,
		Name:  row.Name,
		Email: row.Email,
		Phone: row.Phone,
		Role:  row.Role,
		Age:   row.Age,
	}
	if row.AvatarPath.Valid {
		user.AvatarPath = row.AvatarPath.String
	}
	if row.CreatedAt.Valid {
		user.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		user.UpdatedAt = row.UpdatedAt.Time
	}

	return user
}
