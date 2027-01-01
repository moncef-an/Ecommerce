package product

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/moncef-an/ecom/internal/database/sqlc"
	"github.com/moncef-an/ecom/internal/models"
)

var (
	ErrProductNotFound  = errors.New("product not found")
	ErrCategoryNotFound = errors.New("category not found")
	ErrProductConflict  = errors.New("product with this name already exists")
)

type ProductRepoInterface interface {
	Create(ctx context.Context, product *models.Product) error
	GetByID(ctx context.Context, id string) (*models.Product, error)
	List(ctx context.Context, limit, offset int, categoryID string) ([]models.Product, int64, error)
	Update(ctx context.Context, product *models.Product, sellerID string) error
	Delete(ctx context.Context, productID string, userID string, userRole models.Role) error
}

type ProductRepository struct {
	queries sqlc.Querier
}

func NewProductRepository(queries sqlc.Querier) ProductRepoInterface {
	return &ProductRepository{
		queries: queries,
	}
}

func (r *ProductRepository) Create(ctx context.Context, product *models.Product) error {
	params := sqlc.CreateProductParams{
		ID:          product.ID,
		Name:        product.Name,
		Description: sql.NullString{String: product.Description, Valid: product.Description != ""},
		Price:       strconv.FormatFloat(product.Price, 'f', 2, 64),
		Stock:       int32(product.Stock),
		CategoryID:  product.CategoryID,
		SellerID:    product.SellerID,
	}

	if err := r.queries.CreateProduct(ctx, params); err != nil {
		return err
	}
	return nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id string) (*models.Product, error) {
	row, err := r.queries.GetProductByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}

	return mapProductRow(
		row.ID, row.Name, row.Description, row.Price, row.Stock,
		row.CategoryID, row.SellerID, row.CreatedAt, row.UpdatedAt,
		row.CID, row.CName, row.CCreatedAt, row.CUpdatedAt,
		row.UID, row.UName, row.UEmail, row.URole, row.UCreatedAt, row.UUpdatedAt,
	), nil
}

func (r *ProductRepository) List(ctx context.Context, limit, offset int, categoryID string) ([]models.Product, int64, error) {
	trimmedCat := strings.TrimSpace(categoryID)

	if trimmedCat != "" {
		total, err := r.queries.CountProductsByCategory(ctx, trimmedCat)
		if err != nil {
			return nil, 0, err
		}

		rows, err := r.queries.ListProductsByCategory(ctx, sqlc.ListProductsByCategoryParams{
			CategoryID: trimmedCat,
			Limit:      int32(limit),
			Offset:     int32(offset),
		})
		if err != nil {
			return nil, 0, err
		}

		products := make([]models.Product, 0, len(rows))
		for _, row := range rows {
			products = append(products, *mapProductRow(
				row.ID, row.Name, row.Description, row.Price, row.Stock,
				row.CategoryID, row.SellerID, row.CreatedAt, row.UpdatedAt,
				row.CID, row.CName, row.CCreatedAt, row.CUpdatedAt,
				row.UID, row.UName, row.UEmail, row.URole, row.UCreatedAt, row.UUpdatedAt,
			))
		}
		return products, total, nil
	}

	total, err := r.queries.CountProducts(ctx)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.queries.ListProducts(ctx, sqlc.ListProductsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}

	products := make([]models.Product, 0, len(rows))
	for _, row := range rows {
		products = append(products, *mapProductRow(
			row.ID, row.Name, row.Description, row.Price, row.Stock,
			row.CategoryID, row.SellerID, row.CreatedAt, row.UpdatedAt,
			row.CID, row.CName, row.CCreatedAt, row.CUpdatedAt,
			row.UID, row.UName, row.UEmail, row.URole, row.UCreatedAt, row.UUpdatedAt,
		))
	}
	return products, total, nil
}

func (r *ProductRepository) Update(ctx context.Context, product *models.Product, sellerID string) error {
	params := sqlc.UpdateProductParams{
		Name:        product.Name,
		Description: sql.NullString{String: product.Description, Valid: product.Description != ""},
		Price:       strconv.FormatFloat(product.Price, 'f', 2, 64),
		Stock:       int32(product.Stock),
		CategoryID:  product.CategoryID,
		SellerID:    product.SellerID,
		ID:          product.ID,
		SellerID_2:  sellerID,
	}

	result, err := r.queries.UpdateProduct(ctx, params)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrProductNotFound
	}

	return nil
}

func (r *ProductRepository) Delete(ctx context.Context, productID string, userID string, userRole models.Role) error {
	var (
		result sql.Result
		err    error
	)

	if userRole == models.RoleAdmin {
		result, err = r.queries.DeleteProductAsAdmin(ctx, productID)
	} else {
		result, err = r.queries.DeleteProductAsSeller(ctx, sqlc.DeleteProductAsSellerParams{
			ID:       productID,
			SellerID: userID,
		})
	}
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrProductNotFound
	}

	return nil
}

func mapProductRow(
	id, name string,
	description sql.NullString,
	priceStr string,
	stock int32,
	categoryID, sellerID string,
	createdAt, updatedAt sql.NullTime,
	cID, cName string,
	cCreatedAt, cUpdatedAt sql.NullTime,
	uID, uName, uEmail string,
	uRole sqlc.UsersRole,
	uCreatedAt, uUpdatedAt sql.NullTime,
) *models.Product {
	price, _ := strconv.ParseFloat(priceStr, 64)
	p := &models.Product{
		ID:          id,
		Name:        name,
		Description: description.String,
		Price:       price,
		Stock:       int(stock),
		CategoryID:  categoryID,
		SellerID:    sellerID,
		Category: models.Category{
			ID:   cID,
			Name: cName,
		},
		Seller: models.User{
			ID:    uID,
			Name:  uName,
			Email: uEmail,
			Role:  models.Role(uRole),
		},
	}
	if createdAt.Valid {
		p.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		p.UpdatedAt = updatedAt.Time
	}
	if cCreatedAt.Valid {
		p.Category.CreatedAt = cCreatedAt.Time
	}
	if cUpdatedAt.Valid {
		p.Category.UpdatedAt = cUpdatedAt.Time
	}
	if uCreatedAt.Valid {
		p.Seller.CreatedAt = uCreatedAt.Time
	}
	if uUpdatedAt.Valid {
		p.Seller.UpdatedAt = uUpdatedAt.Time
	}
	return p
}
