-- name: CreateOrder :exec
INSERT INTO orders (
    id,
    user_id,
    status,
    total_price
) VALUES (
    ?, ?, ?, ?
);

-- name: CreateOrderItem :exec
INSERT INTO order_items (
    id,
    order_id,
    product_id,
    quantity,
    price
) VALUES (
    ?, ?, ?, ?, ?
);

-- name: GetUserOrders :many
SELECT
    id,
    user_id,
    status,
    total_price,
    created_at,
    updated_at
FROM orders
WHERE user_id = ?
ORDER BY created_at DESC;

-- name: GetOrderByID :one
SELECT
    id,
    user_id,
    status,
    total_price,
    created_at,
    updated_at
FROM orders
WHERE id = ?
LIMIT 1;

-- name: GetOrderByIDAndUserID :one
SELECT
    id,
    user_id,
    status,
    total_price,
    created_at,
    updated_at
FROM orders
WHERE id = ? AND user_id = ?
LIMIT 1;

-- name: GetOrderItemsByOrderID :many
SELECT
    id,
    order_id,
    product_id,
    quantity,
    price
FROM order_items
WHERE order_id = ?;

-- name: GetOrderItemsWithProductByOrderID :many
SELECT
    oi.id,
    oi.order_id,
    oi.product_id,
    oi.quantity,
    oi.price,
    p.id AS p_id,
    p.name AS p_name,
    p.description AS p_description,
    p.price AS p_price,
    p.stock AS p_stock,
    p.category_id AS p_category_id,
    p.seller_id AS p_seller_id,
    p.created_at AS p_created_at,
    p.updated_at AS p_updated_at
FROM order_items oi
JOIN products p ON p.id = oi.product_id
WHERE oi.order_id = ?;

-- name: UpdateOrderStatus :execresult
UPDATE orders
SET status = ?
WHERE id = ?;
