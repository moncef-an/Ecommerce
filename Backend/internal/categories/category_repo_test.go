package categories

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/moncef-an/ecom/internal/database/sqlc"
	"github.com/moncef-an/ecom/internal/models"
)

var errTestDB = errors.New("db error")

type fakeQuerier struct {
	sqlc.Querier
	createCategoryFn    func(ctx context.Context, arg sqlc.CreateCategoryParams) error
	getAllCategoriesFn  func(ctx context.Context, limit int32) ([]sqlc.Category, error)
	getCategoryByIDFn   func(ctx context.Context, id string) (sqlc.Category, error)
	getCategoryByNameFn func(ctx context.Context, name string) (sqlc.Category, error)
	updateCategoryFn    func(ctx context.Context, arg sqlc.UpdateCategoryParams) (sql.Result, error)
	deleteCategoryFn    func(ctx context.Context, id string) (sql.Result, error)
}

func (f *fakeQuerier) CreateCategory(ctx context.Context, arg sqlc.CreateCategoryParams) error {
	return f.createCategoryFn(ctx, arg)
}

func (f *fakeQuerier) GetAllCategories(ctx context.Context, limit int32) ([]sqlc.Category, error) {
	return f.getAllCategoriesFn(ctx, limit)
}

func (f *fakeQuerier) GetCategoryByID(ctx context.Context, id string) (sqlc.Category, error) {
	return f.getCategoryByIDFn(ctx, id)
}

func (f *fakeQuerier) GetCategoryByName(ctx context.Context, name string) (sqlc.Category, error) {
	return f.getCategoryByNameFn(ctx, name)
}

func (f *fakeQuerier) UpdateCategory(ctx context.Context, arg sqlc.UpdateCategoryParams) (sql.Result, error) {
	return f.updateCategoryFn(ctx, arg)
}

func (f *fakeQuerier) DeleteCategory(ctx context.Context, id string) (sql.Result, error) {
	return f.deleteCategoryFn(ctx, id)
}

type fakeResult struct {
	rowsAffected int64
	err          error
}

func (r fakeResult) LastInsertId() (int64, error) { return 0, nil }
func (r fakeResult) RowsAffected() (int64, error) { return r.rowsAffected, r.err }

func TestCategoryRepository_CreateCategory(t *testing.T) {
	input := &models.Category{
		ID:   "cat-1",
		Name: "Laptops",
	}

	t.Run("success", func(t *testing.T) {
		var got sqlc.CreateCategoryParams
		q := &fakeQuerier{
			createCategoryFn: func(ctx context.Context, arg sqlc.CreateCategoryParams) error {
				got = arg
				return nil
			},
		}

		repo := NewCategoryRepository(q)
		if err := repo.CreateCategory(t.Context(), input); err != nil {
			t.Fatalf("CreateCategory() unexpected error = %v", err)
		}
		if got.ID != input.ID || got.Name != input.Name {
			t.Fatalf("CreateCategory() params mismatch: got %+v", got)
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			createCategoryFn: func(ctx context.Context, arg sqlc.CreateCategoryParams) error {
				return errTestDB
			},
		}

		repo := NewCategoryRepository(q)
		if err := repo.CreateCategory(t.Context(), input); !errors.Is(err, errTestDB) {
			t.Fatalf("CreateCategory() error = %v, want %v", err, errTestDB)
		}
	})
}
