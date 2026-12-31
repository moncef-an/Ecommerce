package categories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/moncef-an/ecom/internal/database/sqlc"
	"github.com/moncef-an/ecom/internal/models"
)

var ErrCategoryNotFound = errors.New("category not found")

type CategoryRepositoryInterface interface {
	CreateCategory(ctx context.Context, category *models.Category) error
	GetAllCategories(ctx context.Context, limit int) ([]models.Category, error)
	GetCategoryByID(ctx context.Context, id string) (*models.Category, error)
	GetCategoryByName(ctx context.Context, name string) (*models.Category, error)
	UpdateCategory(ctx context.Context, category *models.Category) error
	DeleteCategory(ctx context.Context, id string) error
}

type CategoryRepository struct {
	queries sqlc.Querier
}

func NewCategoryRepository(queries sqlc.Querier) CategoryRepositoryInterface {
	return &CategoryRepository{
		queries: queries,
	}
}

func (r *CategoryRepository) CreateCategory(ctx context.Context, category *models.Category) error {
	params := sqlc.CreateCategoryParams{
		ID:   category.ID,
		Name: category.Name,
	}

	if err := r.queries.CreateCategory(ctx, params); err != nil {
		return fmt.Errorf("failed to create category: %w", err)
	}
	return nil
}

func (r *CategoryRepository) GetAllCategories(ctx context.Context, limit int) ([]models.Category, error) {
	rows, err := r.queries.GetAllCategories(ctx, int32(limit))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch categories: %w", err)
	}

	categories := make([]models.Category, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, *toCategoryModel(row))
	}
	return categories, nil
}

func (r *CategoryRepository) GetCategoryByID(ctx context.Context, id string) (*models.Category, error) {
	row, err := r.queries.GetCategoryByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		return nil, fmt.Errorf("failed to get category by id: %w", err)
	}
	return toCategoryModel(row), nil
}

func (r *CategoryRepository) GetCategoryByName(ctx context.Context, name string) (*models.Category, error) {
	row, err := r.queries.GetCategoryByName(ctx, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		return nil, fmt.Errorf("failed to get category by name: %w", err)
	}
	return toCategoryModel(row), nil
}

func (r *CategoryRepository) UpdateCategory(ctx context.Context, category *models.Category) error {
	params := sqlc.UpdateCategoryParams{
		ID:   category.ID,
		Name: category.Name,
	}

	result, err := r.queries.UpdateCategory(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to update category: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrCategoryNotFound
	}

	return nil
}

func (r *CategoryRepository) DeleteCategory(ctx context.Context, id string) error {
	result, err := r.queries.DeleteCategory(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrCategoryNotFound
	}

	return nil
}

func toCategoryModel(c sqlc.Category) *models.Category {
	cat := &models.Category{
		ID:   c.ID,
		Name: c.Name,
	}
	if c.CreatedAt.Valid {
		cat.CreatedAt = c.CreatedAt.Time
	}
	if c.UpdatedAt.Valid {
		cat.UpdatedAt = c.UpdatedAt.Time
	}
	return cat
}
