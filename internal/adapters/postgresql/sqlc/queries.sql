-- name: ListProducts :many
SELECT
    *
FROM
    products;

-- name: FindProductByID :one
SELECT * FROM products WHERE id = $1;

-- name: CreateProduct :exec
INSERT INTO products (name, price_in_centers, quantity) VALUES ($1, $2, $3) RETURNING id;

-- name: FindProductByName :one
SELECT * FROM products WHERE name = $1;

-- name: PlaceOrder :one
INSERT INTO orders (
    customer_id
) VALUES ($1) RETURNING *;

-- name: CreateOrderItem :one
INSERT INTO order_items (
    order_id,
    product_id,
    quantity,
    price_in_centers
) VALUES ($1, $2, $3, $4) RETURNING *;