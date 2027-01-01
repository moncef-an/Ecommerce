package cart

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/moncef-an/ecom/internal/database/sqlc"
)

var errTestDB = errors.New("db error")

type fakeQuerier struct {
	sqlc.Querier
	getCartByUserIDFn                func(ctx context.Context, userID string) (sqlc.Cart, error)
	getCartItemsWithProductByCartIDFn func(ctx context.Context, cartID string) ([]sqlc.GetCartItemsWithProductByCartIDRow, error)
	checkProductExistsFn             func(ctx context.Context, id string) (string, error)
	createCartFn                     func(ctx context.Context, arg sqlc.CreateCartParams) error
	getCartItemByCartAndProductFn    func(ctx context.Context, arg sqlc.GetCartItemByCartAndProductParams) (sqlc.CartItem, error)
	createCartItemFn                 func(ctx context.Context, arg sqlc.CreateCartItemParams) error
	incrementCartItemQuantityFn      func(ctx context.Context, arg sqlc.IncrementCartItemQuantityParams) error
	updateCartItemQuantityFn         func(ctx context.Context, arg sqlc.UpdateCartItemQuantityParams) (sql.Result, error)
	removeCartItemFn                 func(ctx context.Context, arg sqlc.RemoveCartItemParams) (sql.Result, error)
	clearCartItemsByUserIDFn         func(ctx context.Context, userID string) error
}

func (f *fakeQuerier) GetCartByUserID(ctx context.Context, userID string) (sqlc.Cart, error) {
	return f.getCartByUserIDFn(ctx, userID)
}

func (f *fakeQuerier) GetCartItemsWithProductByCartID(ctx context.Context, cartID string) ([]sqlc.GetCartItemsWithProductByCartIDRow, error) {
	return f.getCartItemsWithProductByCartIDFn(ctx, cartID)
}

func (f *fakeQuerier) CheckProductExists(ctx context.Context, id string) (string, error) {
	return f.checkProductExistsFn(ctx, id)
}

func (f *fakeQuerier) CreateCart(ctx context.Context, arg sqlc.CreateCartParams) error {
	return f.createCartFn(ctx, arg)
}

func (f *fakeQuerier) GetCartItemByCartAndProduct(ctx context.Context, arg sqlc.GetCartItemByCartAndProductParams) (sqlc.CartItem, error) {
	return f.getCartItemByCartAndProductFn(ctx, arg)
}

func (f *fakeQuerier) CreateCartItem(ctx context.Context, arg sqlc.CreateCartItemParams) error {
	return f.createCartItemFn(ctx, arg)
}

func (f *fakeQuerier) IncrementCartItemQuantity(ctx context.Context, arg sqlc.IncrementCartItemQuantityParams) error {
	return f.incrementCartItemQuantityFn(ctx, arg)
}

func (f *fakeQuerier) UpdateCartItemQuantity(ctx context.Context, arg sqlc.UpdateCartItemQuantityParams) (sql.Result, error) {
	return f.updateCartItemQuantityFn(ctx, arg)
}

func (f *fakeQuerier) RemoveCartItem(ctx context.Context, arg sqlc.RemoveCartItemParams) (sql.Result, error) {
	return f.removeCartItemFn(ctx, arg)
}

func (f *fakeQuerier) ClearCartItemsByUserID(ctx context.Context, userID string) error {
	return f.clearCartItemsByUserIDFn(ctx, userID)
}

type fakeResult struct {
	rowsAffected int64
	err          error
}

func (r fakeResult) LastInsertId() (int64, error) { return 0, nil }
func (r fakeResult) RowsAffected() (int64, error) { return r.rowsAffected, r.err }

func newTestRepo(q *fakeQuerier) *CartRepoStruct {
	return &CartRepoStruct{
		queries: q,
		withTx: func(ctx context.Context, fn func(q sqlc.Querier) error) error {
			return fn(q)
		},
	}
}

func TestCartRepository_GetCartByUserID(t *testing.T) {
	now := time.Now().Truncate(time.Second)

	t.Run("success with items and products", func(t *testing.T) {
		q := &fakeQuerier{
			getCartByUserIDFn: func(ctx context.Context, userID string) (sqlc.Cart, error) {
				return sqlc.Cart{
					ID:        "cart-1",
					UserID:    userID,
					CreatedAt: sql.NullTime{Time: now, Valid: true},
					UpdatedAt: sql.NullTime{Time: now, Valid: true},
				}, nil
			},
			getCartItemsWithProductByCartIDFn: func(ctx context.Context, cartID string) ([]sqlc.GetCartItemsWithProductByCartIDRow, error) {
				return []sqlc.GetCartItemsWithProductByCartIDRow{
					{
						ID:           "item-1",
						CartID:       cartID,
						ProductID:    "prod-1",
						Quantity:     2,
						CreatedAt:    sql.NullTime{Time: now, Valid: true},
						UpdatedAt:    sql.NullTime{Time: now, Valid: true},
						PID:          "prod-1",
						PName:        "Laptop",
						PDescription: sql.NullString{String: "Gaming laptop", Valid: true},
						PPrice:       "1299.99",
						PStock:       5,
						PCategoryID:  "cat-1",
						PSellerID:    "seller-1",
					},
				}, nil
			},
		}

		repo := newTestRepo(q)
		cart, err := repo.GetCartByUserID(t.Context(), "user-1")
		if err != nil {
			t.Fatalf("GetCartByUserID() unexpected error = %v", err)
		}
		if cart.ID != "cart-1" || cart.UserID != "user-1" || len(cart.Items) != 1 {
			t.Fatalf("unexpected cart: %+v", cart)
		}
		if cart.Items[0].Product.Price != 1299.99 || cart.Items[0].Product.Name != "Laptop" || cart.Items[0].Quantity != 2 {
			t.Fatalf("unexpected cart item: %+v", cart.Items[0])
		}
	})

	t.Run("not found returns ErrCartNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			getCartByUserIDFn: func(ctx context.Context, userID string) (sqlc.Cart, error) {
				return sqlc.Cart{}, sql.ErrNoRows
			},
		}

		repo := newTestRepo(q)
		if _, err := repo.GetCartByUserID(t.Context(), "missing"); !errors.Is(err, ErrCartNotFound) {
			t.Fatalf("GetCartByUserID() error = %v, want %v", err, ErrCartNotFound)
		}
	})

	t.Run("items query error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			getCartByUserIDFn: func(ctx context.Context, userID string) (sqlc.Cart, error) {
				return sqlc.Cart{ID: "cart-1", UserID: userID}, nil
			},
			getCartItemsWithProductByCartIDFn: func(ctx context.Context, cartID string) ([]sqlc.GetCartItemsWithProductByCartIDRow, error) {
				return nil, errTestDB
			},
		}

		repo := newTestRepo(q)
		if _, err := repo.GetCartByUserID(t.Context(), "user-1"); !errors.Is(err, errTestDB) {
			t.Fatalf("GetCartByUserID() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestCartRepository_AddItem(t *testing.T) {
	t.Run("creates cart and inserts new item", func(t *testing.T) {
		cartCreated := false
		itemCreated := false

		q := &fakeQuerier{
			checkProductExistsFn: func(ctx context.Context, id string) (string, error) {
				return id, nil
			},
			getCartByUserIDFn: func(ctx context.Context, userID string) (sqlc.Cart, error) {
				return sqlc.Cart{}, sql.ErrNoRows
			},
			createCartFn: func(ctx context.Context, arg sqlc.CreateCartParams) error {
				cartCreated = true
				return nil
			},
			getCartItemByCartAndProductFn: func(ctx context.Context, arg sqlc.GetCartItemByCartAndProductParams) (sqlc.CartItem, error) {
				return sqlc.CartItem{}, sql.ErrNoRows
			},
			createCartItemFn: func(ctx context.Context, arg sqlc.CreateCartItemParams) error {
				itemCreated = true
				if arg.ProductID != "prod-1" || arg.Quantity != 2 {
					t.Fatalf("unexpected item params: %+v", arg)
				}
				return nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.AddItem(t.Context(), "user-1", "prod-1", 2); err != nil {
			t.Fatalf("AddItem() unexpected error = %v", err)
		}
		if !cartCreated || !itemCreated {
			t.Fatalf("expected cart and item to be created (cart=%v, item=%v)", cartCreated, itemCreated)
		}
	})

	t.Run("increments quantity when item already exists", func(t *testing.T) {
		incremented := false

		q := &fakeQuerier{
			checkProductExistsFn: func(ctx context.Context, id string) (string, error) {
				return id, nil
			},
			getCartByUserIDFn: func(ctx context.Context, userID string) (sqlc.Cart, error) {
				return sqlc.Cart{ID: "cart-1", UserID: userID}, nil
			},
			getCartItemByCartAndProductFn: func(ctx context.Context, arg sqlc.GetCartItemByCartAndProductParams) (sqlc.CartItem, error) {
				return sqlc.CartItem{ID: "item-1", CartID: "cart-1", ProductID: "prod-1", Quantity: 1}, nil
			},
			incrementCartItemQuantityFn: func(ctx context.Context, arg sqlc.IncrementCartItemQuantityParams) error {
				incremented = true
				if arg.ID != "item-1" || arg.Quantity != 3 {
					t.Fatalf("unexpected increment params: %+v", arg)
				}
				return nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.AddItem(t.Context(), "user-1", "prod-1", 3); err != nil {
			t.Fatalf("AddItem() unexpected error = %v", err)
		}
		if !incremented {
			t.Fatal("expected IncrementCartItemQuantity to be called")
		}
	})

	t.Run("missing product returns ErrProductNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			checkProductExistsFn: func(ctx context.Context, id string) (string, error) {
				return "", sql.ErrNoRows
			},
		}

		repo := newTestRepo(q)
		if err := repo.AddItem(t.Context(), "user-1", "missing", 1); !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("AddItem() error = %v, want %v", err, ErrProductNotFound)
		}
	})

	t.Run("db error while checking product is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			checkProductExistsFn: func(ctx context.Context, id string) (string, error) {
				return "", errTestDB
			},
		}

		repo := newTestRepo(q)
		if err := repo.AddItem(t.Context(), "user-1", "prod-1", 1); !errors.Is(err, errTestDB) {
			t.Fatalf("AddItem() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestCartRepository_UpdateItemQuantity(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		q := &fakeQuerier{
			updateCartItemQuantityFn: func(ctx context.Context, arg sqlc.UpdateCartItemQuantityParams) (sql.Result, error) {
				if arg.UserID != "user-1" || arg.ID != "item-1" || arg.Quantity != 5 {
					t.Fatalf("unexpected params: %+v", arg)
				}
				return fakeResult{rowsAffected: 1}, nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.UpdateItemQuantity(t.Context(), "user-1", "item-1", 5); err != nil {
			t.Fatalf("UpdateItemQuantity() unexpected error = %v", err)
		}
	})

	t.Run("zero rows affected returns ErrCartItemNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			updateCartItemQuantityFn: func(ctx context.Context, arg sqlc.UpdateCartItemQuantityParams) (sql.Result, error) {
				return fakeResult{rowsAffected: 0}, nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.UpdateItemQuantity(t.Context(), "user-1", "missing", 5); !errors.Is(err, ErrCartItemNotFound) {
			t.Fatalf("UpdateItemQuantity() error = %v, want %v", err, ErrCartItemNotFound)
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			updateCartItemQuantityFn: func(ctx context.Context, arg sqlc.UpdateCartItemQuantityParams) (sql.Result, error) {
				return nil, errTestDB
			},
		}

		repo := newTestRepo(q)
		if err := repo.UpdateItemQuantity(t.Context(), "user-1", "item-1", 5); !errors.Is(err, errTestDB) {
			t.Fatalf("UpdateItemQuantity() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestCartRepository_RemoveItem(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		q := &fakeQuerier{
			removeCartItemFn: func(ctx context.Context, arg sqlc.RemoveCartItemParams) (sql.Result, error) {
				if arg.UserID != "user-1" || arg.ID != "item-1" {
					t.Fatalf("unexpected params: %+v", arg)
				}
				return fakeResult{rowsAffected: 1}, nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.RemoveItem(t.Context(), "user-1", "item-1"); err != nil {
			t.Fatalf("RemoveItem() unexpected error = %v", err)
		}
	})

	t.Run("zero rows affected returns ErrCartItemNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			removeCartItemFn: func(ctx context.Context, arg sqlc.RemoveCartItemParams) (sql.Result, error) {
				return fakeResult{rowsAffected: 0}, nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.RemoveItem(t.Context(), "user-1", "missing"); !errors.Is(err, ErrCartItemNotFound) {
			t.Fatalf("RemoveItem() error = %v, want %v", err, ErrCartItemNotFound)
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			removeCartItemFn: func(ctx context.Context, arg sqlc.RemoveCartItemParams) (sql.Result, error) {
				return nil, errTestDB
			},
		}

		repo := newTestRepo(q)
		if err := repo.RemoveItem(t.Context(), "user-1", "item-1"); !errors.Is(err, errTestDB) {
			t.Fatalf("RemoveItem() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestCartRepository_ClearCart(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		called := false
		q := &fakeQuerier{
			clearCartItemsByUserIDFn: func(ctx context.Context, userID string) error {
				called = true
				if userID != "user-1" {
					t.Fatalf("unexpected userID: %s", userID)
				}
				return nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.ClearCart(t.Context(), "user-1"); err != nil {
			t.Fatalf("ClearCart() unexpected error = %v", err)
		}
		if !called {
			t.Fatal("expected ClearCartItemsByUserID to be called")
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			clearCartItemsByUserIDFn: func(ctx context.Context, userID string) error {
				return errTestDB
			},
		}

		repo := newTestRepo(q)
		if err := repo.ClearCart(t.Context(), "user-1"); !errors.Is(err, errTestDB) {
			t.Fatalf("ClearCart() error = %v, want %v", err, errTestDB)
		}
	})
}
