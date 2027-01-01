-- name: GetCartByUserID :one
SELECT
    id,
    user_id,
    created_at,
    updated_at
FROM carts
WHERE user_id = ?
LIMIT 1;

-- name: CreateCart :exec
INSERT INTO carts (
    id,
    user_id
) VALUES (
    ?, ?
);

-- name: GetCartItemsWithProductByCartID :many
SELECT
    ci.id,
    ci.cart_id,
    ci.product_id,
    ci.quantity,
    ci.created_at,
    ci.updated_at,
    p.id AS p_id,
    p.name AS p_name,
    p.description AS p_description,
    p.price AS p_price,
    p.stock AS p_stock,
    p.category_id AS p_category_id,
    p.seller_id AS p_seller_id,
    p.created_at AS p_created_at,
    p.updated_at AS p_updated_at
FROM cart_items ci
JOIN products p ON p.id = ci.product_id
WHERE ci.cart_id = ?;

-- name: GetCartItemsByCartID :many
SELECT
    id,
    cart_id,
    product_id,
    quantity,
    created_at,
    updated_at
FROM cart_items
WHERE cart_id = ?;

-- name: GetCartItemByCartAndProduct :one
SELECT
    id,
    cart_id,
    product_id,
    quantity,
    created_at,
    updated_at
FROM cart_items
WHERE cart_id = ? AND product_id = ?
LIMIT 1;

-- name: CreateCartItem :exec
INSERT INTO cart_items (
    id,
    cart_id,
    product_id,
    quantity
) VALUES (
    ?, ?, ?, ?
);

-- name: IncrementCartItemQuantity :exec
UPDATE cart_items
SET quantity = quantity + ?
WHERE id = ?;

-- name: UpdateCartItemQuantity :execresult
UPDATE cart_items
SET quantity = ?
WHERE cart_items.id = ?
  AND cart_items.cart_id IN (SELECT carts.id FROM carts WHERE carts.user_id = ?);

-- name: RemoveCartItem :execresult
DELETE FROM cart_items
WHERE cart_items.id = ?
  AND cart_items.cart_id IN (SELECT carts.id FROM carts WHERE carts.user_id = ?);

-- name: ClearCartItemsByUserID :exec
DELETE FROM cart_items
WHERE cart_items.cart_id IN (SELECT carts.id FROM carts WHERE carts.user_id = ?);

-- name: CheckProductExists :one
SELECT id
FROM products
WHERE id = ?
LIMIT 1;

-- name: ClearCartItemsByCartID :exec
DELETE FROM cart_items
WHERE cart_id = ?;
