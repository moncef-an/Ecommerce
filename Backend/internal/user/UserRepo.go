package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"github.com/moncef-an/ecom/internal/database/sqlc"
	models "github.com/moncef-an/ecom/internal/models"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrEmailExists  = errors.New("user email already exists")
)

type UserRepositoryInterface interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
}

type UserRepository struct {
	queries sqlc.Querier
}

func NewUserRepository(queries sqlc.Querier) UserRepositoryInterface {
	return &UserRepository{queries: queries}
}

func (r *UserRepository) CreateUser(ctx context.Context, user *models.User) error {
	params := sqlc.CreateUserParams{
		ID:           user.ID,
		Name:         user.Name,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         sqlc.UsersRole(user.Role),
	}

	if err := r.queries.CreateUser(ctx, params); err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrEmailExists
		}
		return fmt.Errorf("UserRepository.CreateUser: %w", err)
	}
	return nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	u, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("UserRepository.GetUserByEmail: %w", err)
	}

	return toUserModel(u), nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	u, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("UserRepository.GetUserByID: %w", err)
	}

	return toUserModel(u), nil
}

func toUserModel(u sqlc.User) *models.User {
	user := &models.User{
		ID:           u.ID,
		Name:         u.Name,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		Role:         models.Role(u.Role),
	}
	if u.CreatedAt.Valid {
		user.CreatedAt = u.CreatedAt.Time
	}
	if u.UpdatedAt.Valid {
		user.UpdatedAt = u.UpdatedAt.Time
	}
	return user
}
