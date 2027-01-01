package product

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
	createProductFn           func(ctx context.Context, arg sqlc.CreateProductParams) error
	getProductByIDFn          func(ctx context.Context, id string) (sqlc.GetProductByIDRow, error)
	countProductsFn           func(ctx context.Context) (int64, error)
	countProductsByCategoryFn func(ctx context.Context, categoryID string) (int64, error)
	listProductsFn            func(ctx context.Context, arg sqlc.ListProductsParams) ([]sqlc.ListProductsRow, error)
	listProductsByCategoryFn  func(ctx context.Context, arg sqlc.ListProductsByCategoryParams) ([]sqlc.ListProductsByCategoryRow, error)
	updateProductFn           func(ctx context.Context, arg sqlc.UpdateProductParams) (sql.Result, error)
	deleteProductAsAdminFn    func(ctx context.Context, id string) (sql.Result, error)
	deleteProductAsSellerFn   func(ctx context.Context, arg sqlc.DeleteProductAsSellerParams) (sql.Result, error)
}

func (f *fakeQuerier) CreateProduct(ctx context.Context, arg sqlc.CreateProductParams) error {
	return f.createProductFn(ctx, arg)
}

func (f *fakeQuerier) GetProductByID(ctx context.Context, id string) (sqlc.GetProductByIDRow, error) {
	return f.getProductByIDFn(ctx, id)
}

func (f *fakeQuerier) CountProducts(ctx context.Context) (int64, error) {
	return f.countProductsFn(ctx)
}

func (f *fakeQuerier) CountProductsByCategory(ctx context.Context, categoryID string) (int64, error) {
	return f.countProductsByCategoryFn(ctx, categoryID)
}

func (f *fakeQuerier) ListProducts(ctx context.Context, arg sqlc.ListProductsParams) ([]sqlc.ListProductsRow, error) {
	return f.listProductsFn(ctx, arg)
}

func (f *fakeQuerier) ListProductsByCategory(ctx context.Context, arg sqlc.ListProductsByCategoryParams) ([]sqlc.ListProductsByCategoryRow, error) {
	return f.listProductsByCategoryFn(ctx, arg)
}

func (f *fakeQuerier) UpdateProduct(ctx context.Context, arg sqlc.UpdateProductParams) (sql.Result, error) {
	return f.updateProductFn(ctx, arg)
}

func (f *fakeQuerier) DeleteProductAsAdmin(ctx context.Context, id string) (sql.Result, error) {
	return f.deleteProductAsAdminFn(ctx, id)
}

func (f *fakeQuerier) DeleteProductAsSeller(ctx context.Context, arg sqlc.DeleteProductAsSellerParams) (sql.Result, error) {
	return f.deleteProductAsSellerFn(ctx, arg)
}

type fakeResult struct {
	rowsAffected int64
	err          error
}

func (r fakeResult) LastInsertId() (int64, error) { return 0, nil }
func (r fakeResult) RowsAffected() (int64, error) { return r.rowsAffected, r.err }

func TestProductRepository_Create(t *testing.T) {
	input := &models.Product{
		ID:          "prod-1",
		Name:        "MacBook Pro",
		Description: "M4 Max",
		Price:       2999.5,
		Stock:       10,
		CategoryID:  "cat-1",
		SellerID:    "seller-1",
	}

	t.Run("success", func(t *testing.T) {
		var got sqlc.CreateProductParams
		q := &fakeQuerier{
			createProductFn: func(ctx context.Context, arg sqlc.CreateProductParams) error {
				got = arg
				return nil
			},
		}

		repo := NewProductRepository(q)
		if err := repo.Create(t.Context(), input); err != nil {
			t.Fatalf("Create() unexpected error = %v", err)
		}
		if got.ID != "prod-1" || got.Price != "2999.50" || got.Stock != 10 || !got.Description.Valid || got.Description.String != "M4 Max" {
			t.Fatalf("Create() unexpected params: %+v", got)
		}
	})

	t.Run("db error", func(t *testing.T) {
		q := &fakeQuerier{
			createProductFn: func(ctx context.Context, arg sqlc.CreateProductParams) error {
				return errTestDB
			},
		}

		repo := NewProductRepository(q)
		if err := repo.Create(t.Context(), input); !errors.Is(err, errTestDB) {
			t.Fatalf("Create() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestProductRepository_GetByID(t *testing.T) {
	t.Run("success with category and seller", func(t *testing.T) {
		q := &fakeQuerier{
			getProductByIDFn: func(ctx context.Context, id string) (sqlc.GetProductByIDRow, error) {
				return sqlc.GetProductByIDRow{
					ID:          id,
					Name:        "MacBook Pro",
					Description: sql.NullString{String: "M4 Max", Valid: true},
					Price:       "2999.50",
					Stock:       10,
					CategoryID:  "cat-1",
					SellerID:    "seller-1",
					CID:         "cat-1",
					CName:       "Laptops",
					UID:         "seller-1",
					UName:       "Seller One",
					UEmail:      "seller@example.com",
					URole:       sqlc.UsersRoleSELLER,
				}, nil
			},
		}

		repo := NewProductRepository(q)
		got, err := repo.GetByID(t.Context(), "prod-1")
		if err != nil {
			t.Fatalf("GetByID() unexpected error = %v", err)
		}
		if got.Price != 2999.5 || got.Category.Name != "Laptops" || got.Seller.Role != models.RoleSeller {
			t.Fatalf("GetByID() unexpected product: %+v", got)
		}
	})

	t.Run("not found returns ErrProductNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			getProductByIDFn: func(ctx context.Context, id string) (sqlc.GetProductByIDRow, error) {
				return sqlc.GetProductByIDRow{}, sql.ErrNoRows
			},
		}

		repo := NewProductRepository(q)
		if _, err := repo.GetByID(t.Context(), "missing"); !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("GetByID() error = %v, want %v", err, ErrProductNotFound)
		}
	})

	t.Run("db error", func(t *testing.T) {
		q := &fakeQuerier{
			getProductByIDFn: func(ctx context.Context, id string) (sqlc.GetProductByIDRow, error) {
				return sqlc.GetProductByIDRow{}, errTestDB
			},
		}

		repo := NewProductRepository(q)
		if _, err := repo.GetByID(t.Context(), "prod-1"); !errors.Is(err, errTestDB) {
			t.Fatalf("GetByID() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestProductRepository_List(t *testing.T) {
	t.Run("all products without category filter", func(t *testing.T) {
		q := &fakeQuerier{
			countProductsFn: func(ctx context.Context) (int64, error) {
				return 1, nil
			},
			listProductsFn: func(ctx context.Context, arg sqlc.ListProductsParams) ([]sqlc.ListProductsRow, error) {
				if arg.Limit != 10 || arg.Offset != 0 {
					t.Fatalf("unexpected pagination: %+v", arg)
				}
				return []sqlc.ListProductsRow{
					{
						ID:         "prod-1",
						Name:       "Phone",
						Price:      "799.00",
						Stock:      4,
						CategoryID: "cat-2",
						SellerID:   "seller-1",
						CID:        "cat-2",
						CName:      "Phones",
						UID:        "seller-1",
						UName:      "Seller One",
						UEmail:     "seller@example.com",
						URole:      sqlc.UsersRoleSELLER,
					},
				}, nil
			},
		}

		repo := NewProductRepository(q)
		products, total, err := repo.List(t.Context(), 10, 0, "")
		if err != nil {
			t.Fatalf("List() unexpected error = %v", err)
		}
		if total != 1 || len(products) != 1 || products[0].Price != 799.0 {
			t.Fatalf("List() unexpected result: total=%d products=%+v", total, products)
		}
	})

	t.Run("filtered by category id", func(t *testing.T) {
		q := &fakeQuerier{
			countProductsByCategoryFn: func(ctx context.Context, categoryID string) (int64, error) {
				if categoryID != "cat-1" {
					t.Fatalf("unexpected categoryID: %s", categoryID)
				}
				return 1, nil
			},
			listProductsByCategoryFn: func(ctx context.Context, arg sqlc.ListProductsByCategoryParams) ([]sqlc.ListProductsByCategoryRow, error) {
				return []sqlc.ListProductsByCategoryRow{
					{
						ID:         "prod-1",
						Name:       "Laptop",
						Price:      "1500.00",
						Stock:      3,
						CategoryID: "cat-1",
						SellerID:   "seller-1",
						CID:        "cat-1",
						CName:      "Laptops",
						UID:        "seller-1",
						UName:      "Seller One",
						UEmail:     "seller@example.com",
						URole:      sqlc.UsersRoleSELLER,
					},
				}, nil
			},
		}

		repo := NewProductRepository(q)
		products, total, err := repo.List(t.Context(), 10, 0, "cat-1")
		if err != nil {
			t.Fatalf("List() unexpected error = %v", err)
		}
		if total != 1 || len(products) != 1 || products[0].Category.Name != "Laptops" {
			t.Fatalf("List() unexpected result: total=%d products=%+v", total, products)
		}
	})

	t.Run("count error", func(t *testing.T) {
		q := &fakeQuerier{
			countProductsFn: func(ctx context.Context) (int64, error) {
				return 0, errTestDB
			},
		}

		repo := NewProductRepository(q)
		if _, _, err := repo.List(t.Context(), 10, 0, ""); !errors.Is(err, errTestDB) {
			t.Fatalf("List() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestProductRepository_Update(t *testing.T) {
	input := &models.Product{
		ID:          "prod-1",
		Name:        "MacBook Pro M4",
		Description: "Updated",
		Price:       3199.99,
		Stock:       8,
		CategoryID:  "cat-1",
		SellerID:    "seller-1",
	}

	t.Run("success", func(t *testing.T) {
		var got sqlc.UpdateProductParams
		q := &fakeQuerier{
			updateProductFn: func(ctx context.Context, arg sqlc.UpdateProductParams) (sql.Result, error) {
				got = arg
				return fakeResult{rowsAffected: 1}, nil
			},
		}

		repo := NewProductRepository(q)
		if err := repo.Update(t.Context(), input, "seller-1"); err != nil {
			t.Fatalf("Update() unexpected error = %v", err)
		}
		if got.ID != "prod-1" || got.SellerID_2 != "seller-1" || got.Price != "3199.99" {
			t.Fatalf("Update() unexpected params: %+v", got)
		}
	})

	t.Run("zero rows affected returns ErrProductNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			updateProductFn: func(ctx context.Context, arg sqlc.UpdateProductParams) (sql.Result, error) {
				return fakeResult{rowsAffected: 0}, nil
			},
		}

		repo := NewProductRepository(q)
		if err := repo.Update(t.Context(), input, "other-seller"); !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("Update() error = %v, want %v", err, ErrProductNotFound)
		}
	})

	t.Run("db error", func(t *testing.T) {
		q := &fakeQuerier{
			updateProductFn: func(ctx context.Context, arg sqlc.UpdateProductParams) (sql.Result, error) {
				return nil, errTestDB
			},
		}

		repo := NewProductRepository(q)
		if err := repo.Update(t.Context(), input, "seller-1"); !errors.Is(err, errTestDB) {
			t.Fatalf("Update() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestProductRepository_Delete(t *testing.T) {
	t.Run("admin deletes any product", func(t *testing.T) {
		calledAdmin := false
		q := &fakeQuerier{
			deleteProductAsAdminFn: func(ctx context.Context, id string) (sql.Result, error) {
				calledAdmin = true
				if id != "prod-1" {
					t.Fatalf("unexpected id: %s", id)
				}
				return fakeResult{rowsAffected: 1}, nil
			},
		}

		repo := NewProductRepository(q)
		if err := repo.Delete(t.Context(), "prod-1", "admin-1", models.RoleAdmin); err != nil {
			t.Fatalf("Delete() unexpected error = %v", err)
		}
		if !calledAdmin {
			t.Fatal("expected DeleteProductAsAdmin to be called")
		}
	})

	t.Run("seller deletes own product", func(t *testing.T) {
		calledSeller := false
		q := &fakeQuerier{
			deleteProductAsSellerFn: func(ctx context.Context, arg sqlc.DeleteProductAsSellerParams) (sql.Result, error) {
				calledSeller = true
				if arg.ID != "prod-1" || arg.SellerID != "seller-1" {
					t.Fatalf("unexpected params: %+v", arg)
				}
				return fakeResult{rowsAffected: 1}, nil
			},
		}

		repo := NewProductRepository(q)
		if err := repo.Delete(t.Context(), "prod-1", "seller-1", models.RoleSeller); err != nil {
			t.Fatalf("Delete() unexpected error = %v", err)
		}
		if !calledSeller {
			t.Fatal("expected DeleteProductAsSeller to be called")
		}
	})

	t.Run("zero rows affected returns ErrProductNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			deleteProductAsSellerFn: func(ctx context.Context, arg sqlc.DeleteProductAsSellerParams) (sql.Result, error) {
				return fakeResult{rowsAffected: 0}, nil
			},
		}

		repo := NewProductRepository(q)
		if err := repo.Delete(t.Context(), "prod-1", "other-seller", models.RoleSeller); !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("Delete() error = %v, want %v", err, ErrProductNotFound)
		}
	})

	t.Run("db error", func(t *testing.T) {
		q := &fakeQuerier{
			deleteProductAsAdminFn: func(ctx context.Context, id string) (sql.Result, error) {
				return nil, errTestDB
			},
		}

		repo := NewProductRepository(q)
		if err := repo.Delete(t.Context(), "prod-1", "admin-1", models.RoleAdmin); !errors.Is(err, errTestDB) {
			t.Fatalf("Delete() error = %v, want %v", err, errTestDB)
		}
	})
}
