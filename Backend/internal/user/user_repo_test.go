package user

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/moncef-an/ecom/internal/database/sqlc"
	models "github.com/moncef-an/ecom/internal/models"
)

type fakeQuerier struct {
	sqlc.Querier
	createUserFn     func(ctx context.Context, arg sqlc.CreateUserParams) error
	getUserByEmailFn func(ctx context.Context, email string) (sqlc.User, error)
	getUserByIDFn    func(ctx context.Context, id string) (sqlc.User, error)
}

func (f *fakeQuerier) CreateUser(ctx context.Context, arg sqlc.CreateUserParams) error {
	return f.createUserFn(ctx, arg)
}

func (f *fakeQuerier) GetUserByEmail(ctx context.Context, email string) (sqlc.User, error) {
	return f.getUserByEmailFn(ctx, email)
}

func (f *fakeQuerier) GetUserByID(ctx context.Context, id string) (sqlc.User, error) {
	return f.getUserByIDFn(ctx, id)
}

func TestUserRepository_CreateUser(t *testing.T) {
	input := &models.User{
		ID:           "user-1",
		Name:         "Alice",
		Email:        "alice@example.com",
		PasswordHash: "hashed-pw",
		Role:         models.RoleUser,
	}

	t.Run("success", func(t *testing.T) {
		var got sqlc.CreateUserParams
		q := &fakeQuerier{
			createUserFn: func(ctx context.Context, arg sqlc.CreateUserParams) error {
				got = arg
				return nil
			},
		}

		repo := NewUserRepository(q)
		if err := repo.CreateUser(t.Context(), input); err != nil {
			t.Fatalf("CreateUser() unexpected error = %v", err)
		}

		if got.ID != input.ID || got.Name != input.Name || got.Email != input.Email ||
			got.PasswordHash != input.PasswordHash || string(got.Role) != string(input.Role) {
			t.Fatalf("CreateUser() params mismatch: got %+v", got)
		}
	})

	t.Run("duplicate email returns ErrEmailExists", func(t *testing.T) {
		q := &fakeQuerier{
			createUserFn: func(ctx context.Context, arg sqlc.CreateUserParams) error {
				return &mysql.MySQLError{Number: 1062, Message: "Duplicate entry"}
			},
		}

		repo := NewUserRepository(q)
		err := repo.CreateUser(t.Context(), input)
		if !errors.Is(err, ErrEmailExists) {
			t.Fatalf("CreateUser() error = %v, want %v", err, ErrEmailExists)
		}
	})

	t.Run("unexpected db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			createUserFn: func(ctx context.Context, arg sqlc.CreateUserParams) error {
				return ErrTestDB
			},
		}

		repo := NewUserRepository(q)
		err := repo.CreateUser(t.Context(), input)
		if !errors.Is(err, ErrTestDB) {
			t.Fatalf("CreateUser() error = %v, want %v", err, ErrTestDB)
		}
	})
}

func TestUserRepository_GetUserByEmail(t *testing.T) {
	now := time.Now().Truncate(time.Second)

	t.Run("success", func(t *testing.T) {
		q := &fakeQuerier{
			getUserByEmailFn: func(ctx context.Context, email string) (sqlc.User, error) {
				if email != "alice@example.com" {
					t.Fatalf("unexpected email: %s", email)
				}
				return sqlc.User{
					ID:           "user-1",
					Name:         "Alice",
					Email:        "alice@example.com",
					PasswordHash: "hashed-pw",
					Role:         sqlc.UsersRoleUSER,
					CreatedAt:    sql.NullTime{Time: now, Valid: true},
					UpdatedAt:    sql.NullTime{Time: now, Valid: true},
				}, nil
			},
		}

		repo := NewUserRepository(q)
		got, err := repo.GetUserByEmail(t.Context(), "alice@example.com")
		if err != nil {
			t.Fatalf("GetUserByEmail() unexpected error = %v", err)
		}
		if got.ID != "user-1" || got.Name != "Alice" || got.Email != "alice@example.com" ||
			got.Role != models.RoleUser || !got.CreatedAt.Equal(now) || !got.UpdatedAt.Equal(now) {
			t.Fatalf("GetUserByEmail() returned unexpected user: %+v", got)
		}
	})

	t.Run("not found returns ErrUserNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			getUserByEmailFn: func(ctx context.Context, email string) (sqlc.User, error) {
				return sqlc.User{}, sql.ErrNoRows
			},
		}

		repo := NewUserRepository(q)
		_, err := repo.GetUserByEmail(t.Context(), "missing@example.com")
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("GetUserByEmail() error = %v, want %v", err, ErrUserNotFound)
		}
	})

	t.Run("unexpected db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			getUserByEmailFn: func(ctx context.Context, email string) (sqlc.User, error) {
				return sqlc.User{}, ErrTestDB
			},
		}

		repo := NewUserRepository(q)
		_, err := repo.GetUserByEmail(t.Context(), "alice@example.com")
		if !errors.Is(err, ErrTestDB) {
			t.Fatalf("GetUserByEmail() error = %v, want %v", err, ErrTestDB)
		}
	})
}

func TestUserRepository_GetUserByID(t *testing.T) {
	now := time.Now().Truncate(time.Second)

	t.Run("success", func(t *testing.T) {
		q := &fakeQuerier{
			getUserByIDFn: func(ctx context.Context, id string) (sqlc.User, error) {
				if id != "user-1" {
					t.Fatalf("unexpected id: %s", id)
				}
				return sqlc.User{
					ID:           "user-1",
					Name:         "Alice",
					Email:        "alice@example.com",
					PasswordHash: "hashed-pw",
					Role:         sqlc.UsersRoleADMIN,
					CreatedAt:    sql.NullTime{Time: now, Valid: true},
					UpdatedAt:    sql.NullTime{Time: now, Valid: true},
				}, nil
			},
		}

		repo := NewUserRepository(q)
		got, err := repo.GetUserByID(t.Context(), "user-1")
		if err != nil {
			t.Fatalf("GetUserByID() unexpected error = %v", err)
		}
		if got.ID != "user-1" || got.Role != models.RoleAdmin || !got.CreatedAt.Equal(now) {
			t.Fatalf("GetUserByID() returned unexpected user: %+v", got)
		}
	})

	t.Run("not found returns ErrUserNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			getUserByIDFn: func(ctx context.Context, id string) (sqlc.User, error) {
				return sqlc.User{}, sql.ErrNoRows
			},
		}

		repo := NewUserRepository(q)
		_, err := repo.GetUserByID(t.Context(), "missing-id")
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("GetUserByID() error = %v, want %v", err, ErrUserNotFound)
		}
	})

	t.Run("unexpected db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			getUserByIDFn: func(ctx context.Context, id string) (sqlc.User, error) {
				return sqlc.User{}, ErrTestDB
			},
		}

		repo := NewUserRepository(q)
		_, err := repo.GetUserByID(t.Context(), "user-1")
		if !errors.Is(err, ErrTestDB) {
			t.Fatalf("GetUserByID() error = %v, want %v", err, ErrTestDB)
		}
	})
}
