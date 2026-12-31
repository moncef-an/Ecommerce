-- name: CreateCategory :exec
INSERT INTO categories (
    id,
    name
) VALUES (
    ?, ?
);

-- name: GetAllCategories :many
SELECT
    id,
    name,
    created_at,
    updated_at
FROM categories
LIMIT ?;

-- name: GetCategoryByID :one
SELECT
    id,
    name,
    created_at,
    updated_at
FROM categories
WHERE id = ?
LIMIT 1;

-- name: GetCategoryByName :one
SELECT
    id,
    name,
    created_at,
    updated_at
FROM categories
WHERE name = ?
LIMIT 1;

-- name: UpdateCategory :execresult
UPDATE categories
SET name = ?
WHERE id = ?;

-- name: DeleteCategory :execresult
DELETE FROM categories
WHERE id = ?;
