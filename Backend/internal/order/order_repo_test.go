package order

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
	createOrderFn                     func(ctx context.Context, arg sqlc.CreateOrderParams) error
	createOrderItemFn                 func(ctx context.Context, arg sqlc.CreateOrderItemParams) error
	getUserOrdersFn                   func(ctx context.Context, userID string) ([]sqlc.Order, error)
	getOrderByIDFn                    func(ctx context.Context, id string) (sqlc.Order, error)
	getOrderByIDAndUserIDFn           func(ctx context.Context, arg sqlc.GetOrderByIDAndUserIDParams) (sqlc.Order, error)
	getOrderItemsByOrderIDFn          func(ctx context.Context, orderID string) ([]sqlc.OrderItem, error)
	getOrderItemsWithProductByOrderFn func(ctx context.Context, orderID string) ([]sqlc.GetOrderItemsWithProductByOrderIDRow, error)
	updateOrderStatusFn               func(ctx context.Context, arg sqlc.UpdateOrderStatusParams) (sql.Result, error)
	getCartByUserIDFn                 func(ctx context.Context, userID string) (sqlc.Cart, error)
	getCartItemsByCartIDFn            func(ctx context.Context, cartID string) ([]sqlc.CartItem, error)
	getProductByIDForUpdateFn         func(ctx context.Context, id string) (sqlc.Product, error)
	incrementProductStockFn           func(ctx context.Context, arg sqlc.IncrementProductStockParams) error
	decrementProductStockFn           func(ctx context.Context, arg sqlc.DecrementProductStockParams) (sql.Result, error)
	clearCartItemsByCartIDFn          func(ctx context.Context, cartID string) error
}

func (f *fakeQuerier) CreateOrder(ctx context.Context, arg sqlc.CreateOrderParams) error {
	return f.createOrderFn(ctx, arg)
}

func (f *fakeQuerier) CreateOrderItem(ctx context.Context, arg sqlc.CreateOrderItemParams) error {
	return f.createOrderItemFn(ctx, arg)
}

func (f *fakeQuerier) GetUserOrders(ctx context.Context, userID string) ([]sqlc.Order, error) {
	return f.getUserOrdersFn(ctx, userID)
}

func (f *fakeQuerier) GetOrderByID(ctx context.Context, id string) (sqlc.Order, error) {
	return f.getOrderByIDFn(ctx, id)
}

func (f *fakeQuerier) GetOrderByIDAndUserID(ctx context.Context, arg sqlc.GetOrderByIDAndUserIDParams) (sqlc.Order, error) {
	return f.getOrderByIDAndUserIDFn(ctx, arg)
}

func (f *fakeQuerier) GetOrderItemsByOrderID(ctx context.Context, orderID string) ([]sqlc.OrderItem, error) {
	return f.getOrderItemsByOrderIDFn(ctx, orderID)
}

func (f *fakeQuerier) GetOrderItemsWithProductByOrderID(ctx context.Context, orderID string) ([]sqlc.GetOrderItemsWithProductByOrderIDRow, error) {
	return f.getOrderItemsWithProductByOrderFn(ctx, orderID)
}

func (f *fakeQuerier) UpdateOrderStatus(ctx context.Context, arg sqlc.UpdateOrderStatusParams) (sql.Result, error) {
	return f.updateOrderStatusFn(ctx, arg)
}

func (f *fakeQuerier) GetCartByUserID(ctx context.Context, userID string) (sqlc.Cart, error) {
	return f.getCartByUserIDFn(ctx, userID)
}

func (f *fakeQuerier) GetCartItemsByCartID(ctx context.Context, cartID string) ([]sqlc.CartItem, error) {
	return f.getCartItemsByCartIDFn(ctx, cartID)
}

func (f *fakeQuerier) GetProductByIDForUpdate(ctx context.Context, id string) (sqlc.Product, error) {
	return f.getProductByIDForUpdateFn(ctx, id)
}

func (f *fakeQuerier) IncrementProductStock(ctx context.Context, arg sqlc.IncrementProductStockParams) error {
	return f.incrementProductStockFn(ctx, arg)
}

func (f *fakeQuerier) DecrementProductStock(ctx context.Context, arg sqlc.DecrementProductStockParams) (sql.Result, error) {
	return f.decrementProductStockFn(ctx, arg)
}

func (f *fakeQuerier) ClearCartItemsByCartID(ctx context.Context, cartID string) error {
	return f.clearCartItemsByCartIDFn(ctx, cartID)
}

type fakeResult struct {
	rowsAffected int64
	err          error
}

func (r fakeResult) LastInsertId() (int64, error) { return 0, nil }
func (r fakeResult) RowsAffected() (int64, error) { return r.rowsAffected, r.err }

func newTestRepo(q *fakeQuerier) *OrderRepoStruct {
	return &OrderRepoStruct{
		queries: q,
		withTx: func(ctx context.Context, fn func(q sqlc.Querier) error) error {
			return fn(q)
		},
	}
}

func TestOrderRepository_CreateOrder(t *testing.T) {
	input := &models.Order{
		ID:         "order-1",
		UserID:     "user-1",
		Status:     models.OrderStatusPending,
		TotalPrice: 199.95,
	}

	t.Run("success", func(t *testing.T) {
		var got sqlc.CreateOrderParams
		q := &fakeQuerier{
			createOrderFn: func(ctx context.Context, arg sqlc.CreateOrderParams) error {
				got = arg
				return nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.CreateOrder(t.Context(), input); err != nil {
			t.Fatalf("CreateOrder() unexpected error = %v", err)
		}
		if got.ID != "order-1" || got.Status != "PENDING" || got.TotalPrice != "199.95" {
			t.Fatalf("CreateOrder() unexpected params: %+v", got)
		}
	})

	t.Run("db error", func(t *testing.T) {
		q := &fakeQuerier{
			createOrderFn: func(ctx context.Context, arg sqlc.CreateOrderParams) error {
				return errTestDB
			},
		}

		repo := newTestRepo(q)
		if err := repo.CreateOrder(t.Context(), input); !errors.Is(err, errTestDB) {
			t.Fatalf("CreateOrder() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestOrderRepository_GetUserOrders(t *testing.T) {
	t.Run("success with items and products", func(t *testing.T) {
		q := &fakeQuerier{
			getUserOrdersFn: func(ctx context.Context, userID string) ([]sqlc.Order, error) {
				return []sqlc.Order{
					{
						ID:         "order-1",
						UserID:     userID,
						Status:     "PENDING",
						TotalPrice: "250.00",
					},
				}, nil
			},
			getOrderItemsWithProductByOrderFn: func(ctx context.Context, orderID string) ([]sqlc.GetOrderItemsWithProductByOrderIDRow, error) {
				return []sqlc.GetOrderItemsWithProductByOrderIDRow{
					{
						ID:        "oi-1",
						OrderID:   orderID,
						ProductID: "prod-1",
						Quantity:  2,
						Price:     "125.00",
						PID:       "prod-1",
						PName:     "Keyboard",
						PPrice:    "125.00",
						PStock:    10,
					},
				}, nil
			},
		}

		repo := newTestRepo(q)
		orders, err := repo.GetUserOrders(t.Context(), "user-1")
		if err != nil {
			t.Fatalf("GetUserOrders() unexpected error = %v", err)
		}
		if len(orders) != 1 || orders[0].TotalPrice != 250.0 || len(orders[0].Items) != 1 || orders[0].Items[0].Product.Name != "Keyboard" {
			t.Fatalf("GetUserOrders() unexpected orders: %+v", orders)
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			getUserOrdersFn: func(ctx context.Context, userID string) ([]sqlc.Order, error) {
				return nil, errTestDB
			},
		}

		repo := newTestRepo(q)
		if _, err := repo.GetUserOrders(t.Context(), "user-1"); !errors.Is(err, errTestDB) {
			t.Fatalf("GetUserOrders() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestOrderRepository_GetOrderByID(t *testing.T) {
	t.Run("success with items", func(t *testing.T) {
		q := &fakeQuerier{
			getOrderByIDFn: func(ctx context.Context, id string) (sqlc.Order, error) {
				return sqlc.Order{
					ID:         id,
					UserID:     "user-1",
					Status:     "CONFIRMED",
					TotalPrice: "99.99",
				}, nil
			},
			getOrderItemsWithProductByOrderFn: func(ctx context.Context, orderID string) ([]sqlc.GetOrderItemsWithProductByOrderIDRow, error) {
				return []sqlc.GetOrderItemsWithProductByOrderIDRow{
					{
						ID:        "oi-1",
						OrderID:   orderID,
						ProductID: "prod-1",
						Quantity:  1,
						Price:     "99.99",
						PID:       "prod-1",
						PName:     "Mouse",
						PPrice:    "99.99",
						PStock:    20,
					},
				}, nil
			},
		}

		repo := newTestRepo(q)
		order, err := repo.GetOrderByID(t.Context(), "order-1")
		if err != nil {
			t.Fatalf("GetOrderByID() unexpected error = %v", err)
		}
		if order.ID != "order-1" || order.Status != models.OrderStatusConfirmed || len(order.Items) != 1 {
			t.Fatalf("GetOrderByID() unexpected order: %+v", order)
		}
	})

	t.Run("not found returns ErrOrderNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			getOrderByIDFn: func(ctx context.Context, id string) (sqlc.Order, error) {
				return sqlc.Order{}, sql.ErrNoRows
			},
		}

		repo := newTestRepo(q)
		if _, err := repo.GetOrderByID(t.Context(), "missing"); !errors.Is(err, ErrOrderNotFound) {
			t.Fatalf("GetOrderByID() error = %v, want %v", err, ErrOrderNotFound)
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			getOrderByIDFn: func(ctx context.Context, id string) (sqlc.Order, error) {
				return sqlc.Order{}, errTestDB
			},
		}

		repo := newTestRepo(q)
		if _, err := repo.GetOrderByID(t.Context(), "order-1"); !errors.Is(err, errTestDB) {
			t.Fatalf("GetOrderByID() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestOrderRepository_UpdateOrderStatus(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		q := &fakeQuerier{
			updateOrderStatusFn: func(ctx context.Context, arg sqlc.UpdateOrderStatusParams) (sql.Result, error) {
				if arg.ID != "order-1" || arg.Status != "SHIPPED" {
					t.Fatalf("unexpected params: %+v", arg)
				}
				return fakeResult{rowsAffected: 1}, nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.UpdateOrderStatus(t.Context(), "order-1", "SHIPPED"); err != nil {
			t.Fatalf("UpdateOrderStatus() unexpected error = %v", err)
		}
	})

	t.Run("zero rows affected returns ErrOrderNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			updateOrderStatusFn: func(ctx context.Context, arg sqlc.UpdateOrderStatusParams) (sql.Result, error) {
				return fakeResult{rowsAffected: 0}, nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.UpdateOrderStatus(t.Context(), "missing", "SHIPPED"); !errors.Is(err, ErrOrderNotFound) {
			t.Fatalf("UpdateOrderStatus() error = %v, want %v", err, ErrOrderNotFound)
		}
	})

	t.Run("db error is wrapped", func(t *testing.T) {
		q := &fakeQuerier{
			updateOrderStatusFn: func(ctx context.Context, arg sqlc.UpdateOrderStatusParams) (sql.Result, error) {
				return nil, errTestDB
			},
		}

		repo := newTestRepo(q)
		if err := repo.UpdateOrderStatus(t.Context(), "order-1", "SHIPPED"); !errors.Is(err, errTestDB) {
			t.Fatalf("UpdateOrderStatus() error = %v, want %v", err, errTestDB)
		}
	})
}

func TestOrderRepository_CancelOrder(t *testing.T) {
	t.Run("success restores stock and marks cancelled", func(t *testing.T) {
		restored := 0
		cancelled := false

		q := &fakeQuerier{
			getOrderByIDAndUserIDFn: func(ctx context.Context, arg sqlc.GetOrderByIDAndUserIDParams) (sqlc.Order, error) {
				return sqlc.Order{ID: arg.ID, UserID: arg.UserID, Status: "PENDING"}, nil
			},
			getOrderItemsByOrderIDFn: func(ctx context.Context, orderID string) ([]sqlc.OrderItem, error) {
				return []sqlc.OrderItem{
					{ID: "oi-1", OrderID: orderID, ProductID: "prod-1", Quantity: 2},
					{ID: "oi-2", OrderID: orderID, ProductID: "prod-2", Quantity: 3},
				}, nil
			},
			incrementProductStockFn: func(ctx context.Context, arg sqlc.IncrementProductStockParams) error {
				restored += int(arg.Stock)
				return nil
			},
			updateOrderStatusFn: func(ctx context.Context, arg sqlc.UpdateOrderStatusParams) (sql.Result, error) {
				if arg.Status == "CANCELLED" {
					cancelled = true
				}
				return fakeResult{rowsAffected: 1}, nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.CancelOrder(t.Context(), "order-1", "user-1"); err != nil {
			t.Fatalf("CancelOrder() unexpected error = %v", err)
		}
		if restored != 5 || !cancelled {
			t.Fatalf("expected stock restored=5 and cancelled=true, got restored=%d cancelled=%v", restored, cancelled)
		}
	})

	t.Run("not found returns ErrOrderNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			getOrderByIDAndUserIDFn: func(ctx context.Context, arg sqlc.GetOrderByIDAndUserIDParams) (sqlc.Order, error) {
				return sqlc.Order{}, sql.ErrNoRows
			},
		}

		repo := newTestRepo(q)
		if err := repo.CancelOrder(t.Context(), "missing", "user-1"); !errors.Is(err, ErrOrderNotFound) {
			t.Fatalf("CancelOrder() error = %v, want %v", err, ErrOrderNotFound)
		}
	})

	t.Run("non-pending order returns ErrOrderCannotBeCancelled", func(t *testing.T) {
		q := &fakeQuerier{
			getOrderByIDAndUserIDFn: func(ctx context.Context, arg sqlc.GetOrderByIDAndUserIDParams) (sqlc.Order, error) {
				return sqlc.Order{ID: arg.ID, UserID: arg.UserID, Status: "SHIPPED"}, nil
			},
		}

		repo := newTestRepo(q)
		if err := repo.CancelOrder(t.Context(), "order-1", "user-1"); !errors.Is(err, ErrOrderCannotBeCancelled) {
			t.Fatalf("CancelOrder() error = %v, want %v", err, ErrOrderCannotBeCancelled)
		}
	})
}

func TestOrderRepository_Checkout(t *testing.T) {
	t.Run("success creates order, items, decrements stock, and clears cart", func(t *testing.T) {
		orderCreated := false
		itemsCreated := 0
		stockDecremented := 0
		cartCleared := false

		q := &fakeQuerier{
			getCartByUserIDFn: func(ctx context.Context, userID string) (sqlc.Cart, error) {
				return sqlc.Cart{ID: "cart-1", UserID: userID}, nil
			},
			getCartItemsByCartIDFn: func(ctx context.Context, cartID string) ([]sqlc.CartItem, error) {
				return []sqlc.CartItem{
					{ID: "ci-1", CartID: cartID, ProductID: "prod-1", Quantity: 2},
				}, nil
			},
			getProductByIDForUpdateFn: func(ctx context.Context, id string) (sqlc.Product, error) {
				return sqlc.Product{ID: id, Name: "Laptop", Price: "1000.00", Stock: 5}, nil
			},
			createOrderFn: func(ctx context.Context, arg sqlc.CreateOrderParams) error {
				orderCreated = true
				if arg.TotalPrice != "2000.00" || arg.Status != "PENDING" {
					t.Fatalf("unexpected order params: %+v", arg)
				}
				return nil
			},
			createOrderItemFn: func(ctx context.Context, arg sqlc.CreateOrderItemParams) error {
				itemsCreated++
				if arg.ProductID != "prod-1" || arg.Quantity != 2 || arg.Price != "1000.00" {
					t.Fatalf("unexpected order item params: %+v", arg)
				}
				return nil
			},
			decrementProductStockFn: func(ctx context.Context, arg sqlc.DecrementProductStockParams) (sql.Result, error) {
				stockDecremented += int(arg.Stock)
				return fakeResult{rowsAffected: 1}, nil
			},
			clearCartItemsByCartIDFn: func(ctx context.Context, cartID string) error {
				cartCleared = true
				return nil
			},
		}

		repo := newTestRepo(q)
		order, err := repo.Checkout(t.Context(), "user-1")
		if err != nil {
			t.Fatalf("Checkout() unexpected error = %v", err)
		}
		if order.TotalPrice != 2000.0 || !orderCreated || itemsCreated != 1 || stockDecremented != 2 || !cartCleared {
			t.Fatalf("unexpected checkout result: order=%+v created=%v items=%d stock=%d cleared=%v",
				order, orderCreated, itemsCreated, stockDecremented, cartCleared)
		}
	})

	t.Run("missing cart returns ErrCartIsEmpty", func(t *testing.T) {
		q := &fakeQuerier{
			getCartByUserIDFn: func(ctx context.Context, userID string) (sqlc.Cart, error) {
				return sqlc.Cart{}, sql.ErrNoRows
			},
		}

		repo := newTestRepo(q)
		if _, err := repo.Checkout(t.Context(), "user-1"); !errors.Is(err, ErrCartIsEmpty) {
			t.Fatalf("Checkout() error = %v, want %v", err, ErrCartIsEmpty)
		}
	})

	t.Run("empty cart items returns ErrCartIsEmpty", func(t *testing.T) {
		q := &fakeQuerier{
			getCartByUserIDFn: func(ctx context.Context, userID string) (sqlc.Cart, error) {
				return sqlc.Cart{ID: "cart-1", UserID: userID}, nil
			},
			getCartItemsByCartIDFn: func(ctx context.Context, cartID string) ([]sqlc.CartItem, error) {
				return []sqlc.CartItem{}, nil
			},
		}

		repo := newTestRepo(q)
		if _, err := repo.Checkout(t.Context(), "user-1"); !errors.Is(err, ErrCartIsEmpty) {
			t.Fatalf("Checkout() error = %v, want %v", err, ErrCartIsEmpty)
		}
	})

	t.Run("missing product returns ErrProductNotFound", func(t *testing.T) {
		q := &fakeQuerier{
			getCartByUserIDFn: func(ctx context.Context, userID string) (sqlc.Cart, error) {
				return sqlc.Cart{ID: "cart-1", UserID: userID}, nil
			},
			getCartItemsByCartIDFn: func(ctx context.Context, cartID string) ([]sqlc.CartItem, error) {
				return []sqlc.CartItem{{ID: "ci-1", CartID: cartID, ProductID: "missing", Quantity: 1}}, nil
			},
			getProductByIDForUpdateFn: func(ctx context.Context, id string) (sqlc.Product, error) {
				return sqlc.Product{}, sql.ErrNoRows
			},
		}

		repo := newTestRepo(q)
		if _, err := repo.Checkout(t.Context(), "user-1"); !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("Checkout() error = %v, want %v", err, ErrProductNotFound)
		}
	})

	t.Run("insufficient stock returns ErrInsufficientStock", func(t *testing.T) {
		q := &fakeQuerier{
			getCartByUserIDFn: func(ctx context.Context, userID string) (sqlc.Cart, error) {
				return sqlc.Cart{ID: "cart-1", UserID: userID}, nil
			},
			getCartItemsByCartIDFn: func(ctx context.Context, cartID string) ([]sqlc.CartItem, error) {
				return []sqlc.CartItem{{ID: "ci-1", CartID: cartID, ProductID: "prod-1", Quantity: 5}}, nil
			},
			getProductByIDForUpdateFn: func(ctx context.Context, id string) (sqlc.Product, error) {
				return sqlc.Product{ID: id, Name: "Laptop", Price: "1000.00", Stock: 2}, nil
			},
		}

		repo := newTestRepo(q)
		if _, err := repo.Checkout(t.Context(), "user-1"); !errors.Is(err, ErrInsufficientStock) {
			t.Fatalf("Checkout() error = %v, want %v", err, ErrInsufficientStock)
		}
	})
}
