package categories

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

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

func TestCategoryRepository_GetAllCategories(t *testing.T) {
	now := time.Now().Truncate(time.Second)

	t.Run("success", func(t *testing.T) {
		q := &fakeQuerier{
			getAllCategoriesFn: func(ctx context.Context, limit int32) ([]sqlc.Category, error) {
				if limit != 10 {
					t.Fatalf("unexpected limit: got %d, want 10", limit)
				}
				return []sqlc.Category{
					{
						ID:        "cat-1",
						Name:      "Laptops",
						CreatedAt: sql.NullTime{Time: now, Valid: true},
						UpdatedAt: sql.NullTime{Time: now, Valid: true},
					},
					{
						ID:        "cat-2",
						Name:      "Phones",
						CreatedAt: sql.NullTime{Time: now, Valid: true},
						UpdatedAt: sql.NullTime{Time: now, Valid: true},
					},
				}, nil
			},
		}

		repo := NewCategoryRepository(q)
		got, err := repo.GetAllCategories(t.Context(), 10)
		if err != nil {
			t.Fatalf("GetAllCategories() unexpected error = %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("GetAllCategories() len = %d, want 2", len(got))
		}
		if got[0].ID != "cat-1" || got[0].Name != "Laptops" || !got[0].CreatedAt.Equal(now) {
			t.Fatalf("GetAllCategories()[0] unexpected value: %+v", got[0])
		}
		if got[1].ID != "cat-2" || got[1].Name != "Phones" {
			t.Fatalf("GetAllCategories()[1] unexpected value: %+v", got[1])
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			getAllCategoriesFn: func(ctx context.Context, limit int32) ([]sqlc.Category, error) {
				return nil, errTestDB
			},
		}

		repo := NewCategoryRepository(q)
		if _, err := repo.GetAllCategories(t.Context(), 10); !errors.Is(err, errTestDB) {
			t.Fatalf("GetAllCategories() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestCategoryRepository_GetCategoryByID(t *testing.T) {
	now := time.Now().Truncate(time.Second)

	t.Run("success", func(t *testing.T) {
		q := &fakeQuerier{
			getCategoryByIDFn: func(ctx context.Context, id string) (sqlc.Category, error) {
				if id != "cat-1" {
					t.Fatalf("unexpected id: %s", id)
				}
				return sqlc.Category{
					ID:        "cat-1",
					Name:      "Laptops",
					CreatedAt: sql.NullTime{Time: now, Valid: true},
					UpdatedAt: sql.NullTime{Time: now, Valid: true},
				}, nil
			},
		}

		repo := NewCategoryRepository(q)
		got, err := repo.GetCategoryByID(t.Context(), "cat-1")
		if err != nil {
			t.Fatalf("GetCategoryByID() unexpected error = %v", err)
		}
		if got.ID != "cat-1" || got.Name != "Laptops" || !got.CreatedAt.Equal(now) || !got.UpdatedAt.Equal(now) {
			t.Fatalf("GetCategoryByID() unexpected value: %+v", got)
		}
	})

	t.Run("not found returns ErrCategoryNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			getCategoryByIDFn: func(ctx context.Context, id string) (sqlc.Category, error) {
				return sqlc.Category{}, sql.ErrNoRows
			},
		}

		repo := NewCategoryRepository(q)
		if _, err := repo.GetCategoryByID(t.Context(), "missing"); !errors.Is(err, ErrCategoryNotFound) {
			t.Fatalf("GetCategoryByID() error = %v, want %v", err, ErrCategoryNotFound)
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			getCategoryByIDFn: func(ctx context.Context, id string) (sqlc.Category, error) {
				return sqlc.Category{}, errTestDB
			},
		}

		repo := NewCategoryRepository(q)
		if _, err := repo.GetCategoryByID(t.Context(), "cat-1"); !errors.Is(err, errTestDB) {
			t.Fatalf("GetCategoryByID() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestCategoryRepository_GetCategoryByName(t *testing.T) {
	now := time.Now().Truncate(time.Second)

	t.Run("success", func(t *testing.T) {
		q := &fakeQuerier{
			getCategoryByNameFn: func(ctx context.Context, name string) (sqlc.Category, error) {
				if name != "Laptops" {
					t.Fatalf("unexpected name: %s", name)
				}
				return sqlc.Category{
					ID:        "cat-1",
					Name:      "Laptops",
					CreatedAt: sql.NullTime{Time: now, Valid: true},
					UpdatedAt: sql.NullTime{Time: now, Valid: true},
				}, nil
			},
		}

		repo := NewCategoryRepository(q)
		got, err := repo.GetCategoryByName(t.Context(), "Laptops")
		if err != nil {
			t.Fatalf("GetCategoryByName() unexpected error = %v", err)
		}
		if got.ID != "cat-1" || got.Name != "Laptops" || !got.CreatedAt.Equal(now) {
			t.Fatalf("GetCategoryByName() unexpected value: %+v", got)
		}
	})

	t.Run("not found returns ErrCategoryNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			getCategoryByNameFn: func(ctx context.Context, name string) (sqlc.Category, error) {
				return sqlc.Category{}, sql.ErrNoRows
			},
		}

		repo := NewCategoryRepository(q)
		if _, err := repo.GetCategoryByName(t.Context(), "Unknown"); !errors.Is(err, ErrCategoryNotFound) {
			t.Fatalf("GetCategoryByName() error = %v, want %v", err, ErrCategoryNotFound)
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			getCategoryByNameFn: func(ctx context.Context, name string) (sqlc.Category, error) {
				return sqlc.Category{}, errTestDB
			},
		}

		repo := NewCategoryRepository(q)
		if _, err := repo.GetCategoryByName(t.Context(), "Laptops"); !errors.Is(err, errTestDB) {
			t.Fatalf("GetCategoryByName() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestCategoryRepository_UpdateCategory(t *testing.T) {
	input := &models.Category{
		ID:   "cat-1",
		Name: "Gaming Laptops",
	}

	t.Run("success", func(t *testing.T) {
		var got sqlc.UpdateCategoryParams
		q := &fakeQuerier{
			updateCategoryFn: func(ctx context.Context, arg sqlc.UpdateCategoryParams) (sql.Result, error) {
				got = arg
				return fakeResult{rowsAffected: 1}, nil
			},
		}

		repo := NewCategoryRepository(q)
		if err := repo.UpdateCategory(t.Context(), input); err != nil {
			t.Fatalf("UpdateCategory() unexpected error = %v", err)
		}
		if got.ID != input.ID || got.Name != input.Name {
			t.Fatalf("UpdateCategory() params mismatch: got %+v", got)
		}
	})

	t.Run("zero rows affected returns ErrCategoryNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			updateCategoryFn: func(ctx context.Context, arg sqlc.UpdateCategoryParams) (sql.Result, error) {
				return fakeResult{rowsAffected: 0}, nil
			},
		}

		repo := NewCategoryRepository(q)
		if err := repo.UpdateCategory(t.Context(), input); !errors.Is(err, ErrCategoryNotFound) {
			t.Fatalf("UpdateCategory() error = %v, want %v", err, ErrCategoryNotFound)
		}
	})

	t.Run("rows affected error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			updateCategoryFn: func(ctx context.Context, arg sqlc.UpdateCategoryParams) (sql.Result, error) {
				return fakeResult{err: errTestDB}, nil
			},
		}

		repo := NewCategoryRepository(q)
		if err := repo.UpdateCategory(t.Context(), input); !errors.Is(err, errTestDB) {
			t.Fatalf("UpdateCategory() error = %v, want %v", err, errTestDB)
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			updateCategoryFn: func(ctx context.Context, arg sqlc.UpdateCategoryParams) (sql.Result, error) {
				return nil, errTestDB
			},
		}

		repo := NewCategoryRepository(q)
		if err := repo.UpdateCategory(t.Context(), input); !errors.Is(err, errTestDB) {
			t.Fatalf("UpdateCategory() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestCategoryRepository_DeleteCategory(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		q := &fakeQuerier{
			deleteCategoryFn: func(ctx context.Context, id string) (sql.Result, error) {
				if id != "cat-1" {
					t.Fatalf("unexpected id: %s", id)
				}
				return fakeResult{rowsAffected: 1}, nil
			},
		}

		repo := NewCategoryRepository(q)
		if err := repo.DeleteCategory(t.Context(), "cat-1"); err != nil {
			t.Fatalf("DeleteCategory() unexpected error = %v", err)
		}
	})

	t.Run("zero rows affected returns ErrCategoryNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			deleteCategoryFn: func(ctx context.Context, id string) (sql.Result, error) {
				return fakeResult{rowsAffected: 0}, nil
			},
		}

		repo := NewCategoryRepository(q)
		if err := repo.DeleteCategory(t.Context(), "missing"); !errors.Is(err, ErrCategoryNotFound) {
			t.Fatalf("DeleteCategory() error = %v, want %v", err, ErrCategoryNotFound)
		}
	})

	t.Run("rows affected error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			deleteCategoryFn: func(ctx context.Context, id string) (sql.Result, error) {
				return fakeResult{err: errTestDB}, nil
			},
		}

		repo := NewCategoryRepository(q)
		if err := repo.DeleteCategory(t.Context(), "cat-1"); !errors.Is(err, errTestDB) {
			t.Fatalf("DeleteCategory() error = %v, want %v", err, errTestDB)
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			deleteCategoryFn: func(ctx context.Context, id string) (sql.Result, error) {
				return nil, errTestDB
			},
		}

		repo := NewCategoryRepository(q)
		if err := repo.DeleteCategory(t.Context(), "cat-1"); !errors.Is(err, errTestDB) {
			t.Fatalf("DeleteCategory() error = %v, want %v", err, errTestDB)
		}
	})
}
