package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/moncef-an/ecom/internal/database/sqlc"
	"github.com/moncef-an/ecom/internal/models"
)

var (
	ErrOrderNotFound          = errors.New("order not found")
	ErrCartIsEmpty            = errors.New("cart is empty")
	ErrProductNotFound        = errors.New("product not found")
	ErrInsufficientStock      = errors.New("insufficient product stock")
	ErrOrderCannotBeCancelled = errors.New("order cannot be cancelled")
)

type Repository interface {
	CreateOrder(ctx context.Context, order *models.Order) error
	GetUserOrders(ctx context.Context, userID string) ([]models.Order, error)
	GetOrderByID(ctx context.Context, id string) (*models.Order, error)
	UpdateOrderStatus(ctx context.Context, id string, status string) error
	CancelOrder(ctx context.Context, id string, userID string) error
	Checkout(ctx context.Context, userID string) (*models.Order, error)
}

type txFunc func(ctx context.Context, fn func(q sqlc.Querier) error) error

type OrderRepoStruct struct {
	db      *sql.DB
	queries sqlc.Querier
	withTx  txFunc
}

func NewRepository(db *sql.DB, queries sqlc.Querier) Repository {
	repo := &OrderRepoStruct{
		db:      db,
		queries: queries,
	}
	repo.withTx = repo.execTx
	return repo
}

func (r *OrderRepoStruct) execTx(ctx context.Context, fn func(q sqlc.Querier) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	q := sqlc.New(tx)
	if err := fn(q); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx err: %v, rollback err: %w", err, rbErr)
		}
		return err
	}

	return tx.Commit()
}

func (r *OrderRepoStruct) CreateOrder(ctx context.Context, order *models.Order) error {
	params := sqlc.CreateOrderParams{
		ID:         order.ID,
		UserID:     order.UserID,
		Status:     string(order.Status),
		TotalPrice: strconv.FormatFloat(order.TotalPrice, 'f', 2, 64),
	}

	return r.queries.CreateOrder(ctx, params)
}

func (r *OrderRepoStruct) GetUserOrders(ctx context.Context, userID string) ([]models.Order, error) {
	rows, err := r.queries.GetUserOrders(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user orders: %w", err)
	}

	orders := make([]models.Order, 0, len(rows))
	for _, row := range rows {
		items, err := r.fetchOrderItemsWithProduct(ctx, row.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get order items: %w", err)
		}
		o := toOrderModel(row)
		o.Items = items
		orders = append(orders, *o)
	}

	return orders, nil
}

func (r *OrderRepoStruct) GetOrderByID(ctx context.Context, id string) (*models.Order, error) {
	row, err := r.queries.GetOrderByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	items, err := r.fetchOrderItemsWithProduct(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}

	o := toOrderModel(row)
	o.Items = items
	return o, nil
}

func (r *OrderRepoStruct) UpdateOrderStatus(ctx context.Context, id string, status string) error {
	res, err := r.queries.UpdateOrderStatus(ctx, sqlc.UpdateOrderStatusParams{
		ID:     id,
		Status: status,
	})
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrOrderNotFound
	}

	return nil
}

func (r *OrderRepoStruct) CancelOrder(ctx context.Context, id string, userID string) error {
	return r.withTx(ctx, func(q sqlc.Querier) error {
		existingOrder, err := q.GetOrderByIDAndUserID(ctx, sqlc.GetOrderByIDAndUserIDParams{
			ID:     id,
			UserID: userID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrOrderNotFound
			}
			return err
		}

		if models.OrderStatus(existingOrder.Status) != models.OrderStatusPending {
			return ErrOrderCannotBeCancelled
		}

		items, err := q.GetOrderItemsByOrderID(ctx, existingOrder.ID)
		if err != nil {
			return err
		}

		for _, item := range items {
			if err := q.IncrementProductStock(ctx, sqlc.IncrementProductStockParams{
				Stock: int32(item.Quantity),
				ID:    item.ProductID,
			}); err != nil {
				return err
			}
		}

		if _, err := q.UpdateOrderStatus(ctx, sqlc.UpdateOrderStatusParams{
			ID:     existingOrder.ID,
			Status: string(models.OrderStatusCancelled),
		}); err != nil {
			return err
		}

		return nil
	})
}

func (r *OrderRepoStruct) Checkout(ctx context.Context, userID string) (*models.Order, error) {
	var createdOrder models.Order

	err := r.withTx(ctx, func(q sqlc.Querier) error {
		cart, err := q.GetCartByUserID(ctx, userID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrCartIsEmpty
			}
			return fmt.Errorf("failed to find cart: %w", err)
		}

		cartItems, err := q.GetCartItemsByCartID(ctx, cart.ID)
		if err != nil {
			return fmt.Errorf("failed to fetch cart items: %w", err)
		}

		if len(cartItems) == 0 {
			return ErrCartIsEmpty
		}

		var totalPrice float64
		orderID := uuid.NewString()
		orderItems := make([]models.OrderItem, 0, len(cartItems))

		for _, item := range cartItems {
			product, err := q.GetProductByIDForUpdate(ctx, item.ProductID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("%w: product ID %s", ErrProductNotFound, item.ProductID)
				}
				return fmt.Errorf("failed to lock product %s: %w", item.ProductID, err)
			}

			if product.Stock < item.Quantity {
				return fmt.Errorf("%w: %s (available: %d, requested: %d)",
					ErrInsufficientStock, product.Name, product.Stock, item.Quantity)
			}

			productPrice, _ := strconv.ParseFloat(product.Price, 64)
			totalPrice += productPrice * float64(item.Quantity)

			orderItems = append(orderItems, models.OrderItem{
				ID:        uuid.NewString(),
				OrderID:   orderID,
				ProductID: product.ID,
				Quantity:  uint(item.Quantity),
				Price:     productPrice,
			})
		}

		createdOrder = models.Order{
			ID:         orderID,
			UserID:     userID,
			Status:     models.OrderStatusPending,
			TotalPrice: totalPrice,
			Items:      orderItems,
		}

		if err := q.CreateOrder(ctx, sqlc.CreateOrderParams{
			ID:         createdOrder.ID,
			UserID:     createdOrder.UserID,
			Status:     string(createdOrder.Status),
			TotalPrice: strconv.FormatFloat(createdOrder.TotalPrice, 'f', 2, 64),
		}); err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}

		for _, item := range orderItems {
			if err := q.CreateOrderItem(ctx, sqlc.CreateOrderItemParams{
				ID:        item.ID,
				OrderID:   item.OrderID,
				ProductID: item.ProductID,
				Quantity:  uint32(item.Quantity),
				Price:     strconv.FormatFloat(item.Price, 'f', 2, 64),
			}); err != nil {
				return fmt.Errorf("failed to create order item for product %s: %w", item.ProductID, err)
			}
		}

		for _, item := range orderItems {
			res, err := q.DecrementProductStock(ctx, sqlc.DecrementProductStockParams{
				Stock:   int32(item.Quantity),
				ID:      item.ProductID,
				Stock_2: int32(item.Quantity),
			})
			if err != nil {
				return fmt.Errorf("failed to update stock for product %s: %w", item.ProductID, err)
			}

			rowsAffected, err := res.RowsAffected()
			if err != nil {
				return fmt.Errorf("failed to check stock update for product %s: %w", item.ProductID, err)
			}
			if rowsAffected == 0 {
				return fmt.Errorf("%w: stock changed concurrently for product %s", ErrInsufficientStock, item.ProductID)
			}
		}

		if err := q.ClearCartItemsByCartID(ctx, cart.ID); err != nil {
			return fmt.Errorf("failed to clear cart items: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &createdOrder, nil
}

func (r *OrderRepoStruct) fetchOrderItemsWithProduct(ctx context.Context, orderID string) ([]models.OrderItem, error) {
	rows, err := r.queries.GetOrderItemsWithProductByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	items := make([]models.OrderItem, 0, len(rows))
	for _, row := range rows {
		itemPrice, _ := strconv.ParseFloat(row.Price, 64)
		productPrice, _ := strconv.ParseFloat(row.PPrice, 64)
		item := models.OrderItem{
			ID:        row.ID,
			OrderID:   row.OrderID,
			ProductID: row.ProductID,
			Quantity:  uint(row.Quantity),
			Price:     itemPrice,
			Product: models.Product{
				ID:          row.PID,
				Name:        row.PName,
				Description: row.PDescription.String,
				Price:       productPrice,
				Stock:       int(row.PStock),
				CategoryID:  row.PCategoryID,
				SellerID:    row.PSellerID,
			},
		}
		if row.PCreatedAt.Valid {
			item.Product.CreatedAt = row.PCreatedAt.Time
		}
		if row.PUpdatedAt.Valid {
			item.Product.UpdatedAt = row.PUpdatedAt.Time
		}
		items = append(items, item)
	}

	return items, nil
}

func toOrderModel(o sqlc.Order) *models.Order {
	totalPrice, _ := strconv.ParseFloat(o.TotalPrice, 64)
	order := &models.Order{
		ID:         o.ID,
		UserID:     o.UserID,
		Status:     models.OrderStatus(o.Status),
		TotalPrice: totalPrice,
	}
	if o.CreatedAt.Valid {
		order.CreatedAt = o.CreatedAt.Time
	}
	if o.UpdatedAt.Valid {
		order.UpdatedAt = o.UpdatedAt.Time
	}
	return order
}
