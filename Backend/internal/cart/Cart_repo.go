package cart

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
	ErrCartNotFound     = errors.New("cart not found")
	ErrCartItemNotFound = errors.New("cart item not found")
	ErrProductNotFound  = errors.New("product not found")
)

type CartRepository interface {
	GetCartByUserID(ctx context.Context, userID string) (*models.Cart, error)
	AddItem(ctx context.Context, userID string, productID string, quantity int) error
	UpdateItemQuantity(ctx context.Context, userID string, cartItemID string, quantity int) error
	RemoveItem(ctx context.Context, userID string, cartItemID string) error
	ClearCart(ctx context.Context, userID string) error
}

type txFunc func(ctx context.Context, fn func(q sqlc.Querier) error) error

type CartRepoStruct struct {
	db      *sql.DB
	queries sqlc.Querier
	withTx  txFunc
}

func NewRepository(db *sql.DB, queries sqlc.Querier) CartRepository {
	repo := &CartRepoStruct{
		db:      db,
		queries: queries,
	}
	repo.withTx = repo.execTx
	return repo
}

func (r *CartRepoStruct) execTx(ctx context.Context, fn func(q sqlc.Querier) error) error {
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

func (r *CartRepoStruct) GetCartByUserID(ctx context.Context, userID string) (*models.Cart, error) {
	c, err := r.queries.GetCartByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCartNotFound
		}
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	itemRows, err := r.queries.GetCartItemsWithProductByCartID(ctx, c.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}

	items := make([]models.CartItem, 0, len(itemRows))
	for _, row := range itemRows {
		price, _ := strconv.ParseFloat(row.PPrice, 64)
		item := models.CartItem{
			ID:        row.ID,
			CartID:    row.CartID,
			ProductID: row.ProductID,
			Quantity:  int(row.Quantity),
			Product: models.Product{
				ID:          row.PID,
				Name:        row.PName,
				Description: row.PDescription.String,
				Price:       price,
				Stock:       int(row.PStock),
				CategoryID:  row.PCategoryID,
				SellerID:    row.PSellerID,
			},
		}
		if row.CreatedAt.Valid {
			item.CreatedAt = row.CreatedAt.Time
		}
		if row.UpdatedAt.Valid {
			item.UpdatedAt = row.UpdatedAt.Time
		}
		if row.PCreatedAt.Valid {
			item.Product.CreatedAt = row.PCreatedAt.Time
		}
		if row.PUpdatedAt.Valid {
			item.Product.UpdatedAt = row.PUpdatedAt.Time
		}
		items = append(items, item)
	}

	cart := &models.Cart{
		ID:     c.ID,
		UserID: c.UserID,
		Items:  items,
	}
	if c.CreatedAt.Valid {
		cart.CreatedAt = c.CreatedAt.Time
	}
	if c.UpdatedAt.Valid {
		cart.UpdatedAt = c.UpdatedAt.Time
	}

	return cart, nil
}

func (r *CartRepoStruct) AddItem(ctx context.Context, userID string, productID string, quantity int) error {
	return r.withTx(ctx, func(q sqlc.Querier) error {
		if _, err := q.CheckProductExists(ctx, productID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrProductNotFound
			}
			return fmt.Errorf("failed to check product: %w", err)
		}

		cart, err := q.GetCartByUserID(ctx, userID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				cartID := uuid.NewString()
				if err := q.CreateCart(ctx, sqlc.CreateCartParams{
					ID:     cartID,
					UserID: userID,
				}); err != nil {
					return fmt.Errorf("failed to create cart: %w", err)
				}
				cart.ID = cartID
				cart.UserID = userID
			} else {
				return fmt.Errorf("failed to find cart: %w", err)
			}
		}

		cartItem, err := q.GetCartItemByCartAndProduct(ctx, sqlc.GetCartItemByCartAndProductParams{
			CartID:    cart.ID,
			ProductID: productID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				if err := q.CreateCartItem(ctx, sqlc.CreateCartItemParams{
					ID:        uuid.NewString(),
					CartID:    cart.ID,
					ProductID: productID,
					Quantity:  int32(quantity),
				}); err != nil {
					return fmt.Errorf("failed to add cart item: %w", err)
				}
			} else {
				return fmt.Errorf("failed to query cart item: %w", err)
			}
		} else {
			if err := q.IncrementCartItemQuantity(ctx, sqlc.IncrementCartItemQuantityParams{
				Quantity: int32(quantity),
				ID:       cartItem.ID,
			}); err != nil {
				return fmt.Errorf("failed to update cart item quantity: %w", err)
			}
		}

		return nil
	})
}

func (r *CartRepoStruct) UpdateItemQuantity(ctx context.Context, userID string, cartItemID string, quantity int) error {
	result, err := r.queries.UpdateCartItemQuantity(ctx, sqlc.UpdateCartItemQuantityParams{
		Quantity: int32(quantity),
		ID:       cartItemID,
		UserID:   userID,
	})
	if err != nil {
		return fmt.Errorf("failed to update cart item quantity: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrCartItemNotFound
	}

	return nil
}

func (r *CartRepoStruct) RemoveItem(ctx context.Context, userID string, cartItemID string) error {
	result, err := r.queries.RemoveCartItem(ctx, sqlc.RemoveCartItemParams{
		ID:     cartItemID,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("failed to remove cart item: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrCartItemNotFound
	}

	return nil
}

func (r *CartRepoStruct) ClearCart(ctx context.Context, userID string) error {
	if err := r.queries.ClearCartItemsByUserID(ctx, userID); err != nil {
		return fmt.Errorf("failed to clear cart: %w", err)
	}

	return nil
}
