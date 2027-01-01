-- name: CreateProduct :exec
INSERT INTO products (
    id,
    name,
    description,
    price,
    stock,
    category_id,
    seller_id
) VALUES (
    ?, ?, ?, ?, ?, ?, ?
);

-- name: GetProductByID :one
SELECT
    p.id,
    p.name,
    p.description,
    p.price,
    p.stock,
    p.category_id,
    p.seller_id,
    p.created_at,
    p.updated_at,
    c.id AS c_id,
    c.name AS c_name,
    c.created_at AS c_created_at,
    c.updated_at AS c_updated_at,
    u.id AS u_id,
    u.name AS u_name,
    u.email AS u_email,
    u.role AS u_role,
    u.created_at AS u_created_at,
    u.updated_at AS u_updated_at
FROM products p
JOIN categories c ON c.id = p.category_id
JOIN users u ON u.id = p.seller_id
WHERE p.id = ?
LIMIT 1;

-- name: GetProductByIDForUpdate :one
SELECT
    id,
    name,
    description,
    price,
    stock,
    category_id,
    seller_id,
    created_at,
    updated_at
FROM products
WHERE id = ?
LIMIT 1
FOR UPDATE;

-- name: CountProducts :one
SELECT COUNT(*) FROM products;

-- name: CountProductsByCategory :one
SELECT COUNT(*) FROM products WHERE category_id = ?;

-- name: ListProducts :many
SELECT
    p.id,
    p.name,
    p.description,
    p.price,
    p.stock,
    p.category_id,
    p.seller_id,
    p.created_at,
    p.updated_at,
    c.id AS c_id,
    c.name AS c_name,
    c.created_at AS c_created_at,
    c.updated_at AS c_updated_at,
    u.id AS u_id,
    u.name AS u_name,
    u.email AS u_email,
    u.role AS u_role,
    u.created_at AS u_created_at,
    u.updated_at AS u_updated_at
FROM products p
JOIN categories c ON c.id = p.category_id
JOIN users u ON u.id = p.seller_id
ORDER BY p.created_at DESC
LIMIT ? OFFSET ?;

-- name: ListProductsByCategory :many
SELECT
    p.id,
    p.name,
    p.description,
    p.price,
    p.stock,
    p.category_id,
    p.seller_id,
    p.created_at,
    p.updated_at,
    c.id AS c_id,
    c.name AS c_name,
    c.created_at AS c_created_at,
    c.updated_at AS c_updated_at,
    u.id AS u_id,
    u.name AS u_name,
    u.email AS u_email,
    u.role AS u_role,
    u.created_at AS u_created_at,
    u.updated_at AS u_updated_at
FROM products p
JOIN categories c ON c.id = p.category_id
JOIN users u ON u.id = p.seller_id
WHERE p.category_id = ?
ORDER BY p.created_at DESC
LIMIT ? OFFSET ?;

-- name: UpdateProduct :execresult
UPDATE products
SET
    name = ?,
    description = ?,
    price = ?,
    stock = ?,
    category_id = ?,
    seller_id = ?
WHERE id = ? AND seller_id = ?;

-- name: DeleteProductAsAdmin :execresult
DELETE FROM products
WHERE id = ?;

-- name: DeleteProductAsSeller :execresult
DELETE FROM products
WHERE id = ? AND seller_id = ?;

-- name: IncrementProductStock :exec
UPDATE products
SET stock = stock + ?
WHERE id = ?;

-- name: DecrementProductStock :execresult
UPDATE products
SET stock = stock - ?
WHERE id = ? AND stock >= ?;
