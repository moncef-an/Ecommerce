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
