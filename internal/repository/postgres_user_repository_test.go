package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"go-rest/internal/domain"
)

func TestPostgresUserRepositoryCreate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(sqlx.NewDb(db, "sqlmock"))

	user := domain.User{
		ID:    "user-1",
		Name:  "Jane Doe",
		Email: "jane@example.com",
		Phone: "+84901234567",
		Role:  "admin",
		Age:   29,
	}

	rows := sqlmock.NewRows([]string{
		"id", "name", "email", "phone", "role", "age", "avatar_path", "created_at", "updated_at",
	}).AddRow(
		user.ID, user.Name, user.Email, user.Phone, user.Role, user.Age, nil, time.Date(2026, 4, 16, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 16, 0, 0, 0, 0, time.UTC),
	)

	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO users")).
		WithArgs(user.ID, user.Name, user.Email, user.Phone, user.Role, user.Age, nil).
		WillReturnRows(rows)

	created, err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if created.Email != user.Email {
		t.Fatalf("Create() email = %q, want %q", created.Email, user.Email)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestPostgresUserRepositoryCreateConflict(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(sqlx.NewDb(db, "sqlmock"))

	user := domain.User{
		ID:    "user-1",
		Name:  "Jane Doe",
		Email: "jane@example.com",
		Phone: "+84901234567",
		Role:  "admin",
		Age:   29,
	}

	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO users")).
		WithArgs(user.ID, user.Name, user.Email, user.Phone, user.Role, user.Age, nil).
		WillReturnError(assertUniqueViolation())

	_, err = repo.Create(context.Background(), user)
	if err == nil {
		t.Fatal("Create() error = nil, want conflict error")
	}

	appErr, ok := err.(*domain.AppError)
	if !ok || appErr.Status != 409 {
		t.Fatalf("Create() error = %#v, want conflict", err)
	}
}

func TestPostgresUserRepositoryList(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(sqlx.NewDb(db, "sqlmock"))
	filter := domain.UserFilter{Role: "admin", Search: "jane", Page: 1, PageSize: 10}

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
	dataRows := sqlmock.NewRows([]string{
		"id", "name", "email", "phone", "role", "age", "avatar_path", "created_at", "updated_at",
	}).AddRow(
		"user-1", "Jane Doe", "jane@example.com", "+84901234567", "admin", 29, nil, time.Date(2026, 4, 16, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 16, 0, 0, 0, 0, time.UTC),
	)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM users")).
		WithArgs(filter.Role, "%jane%", "%jane%").
		WillReturnRows(countRows)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, name, email, phone, role, age, avatar_path, created_at, updated_at FROM users")).
		WithArgs(filter.Role, "%jane%", "%jane%", filter.PageSize, 0).
		WillReturnRows(dataRows)

	users, total, err := repo.List(context.Background(), filter)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if total != 1 || len(users) != 1 {
		t.Fatalf("List() = total %d len %d, want 1 and 1", total, len(users))
	}
}

func TestPostgresUserRepositoryDeleteNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	repo := NewPostgresUserRepository(sqlx.NewDb(db, "sqlmock"))

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM users WHERE id = $1")).
		WithArgs("missing").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = repo.Delete(context.Background(), "missing")
	if err == nil {
		t.Fatal("Delete() error = nil, want not found")
	}
}

func assertUniqueViolation() error {
	return &pq.Error{Code: "23505"}
}
