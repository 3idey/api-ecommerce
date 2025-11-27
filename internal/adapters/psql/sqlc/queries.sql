-- name: ListProducts :many
SELECT *
FROM products;
-- name: FindProductByID :one
SELECT *
FROM products
WHERE id = $1;
-- name: AddProduct :one
INSERT INTO products(name, price_in_cents)
VALUES ($1, $2)
RETURNING *;
-- name: UpdateProduct :one
UPDATE products
SET name = $2,
    price_in_cents = $3
WHERE id = $1
RETURNING *;
-- name: DeleteProduct :one
DELETE FROM products
WHERE id = $1
RETURNING *;
-- name: CreateOrder :one
INSERT INTO orders(customer_id)
VALUES ($1)
RETURNING *;
-- name: CreateOrderItem :one
INSERT INTO order_items(order_id, product_id, quantity, price_in_cents)
VALUES ($1, $2, $3, $4)
RETURNING *;
-- name: ListOrders :many
SELECT *
FROM orders
    LEFT JOIN order_items ON orders.id = order_items.order_id;
-- name: FindOrderByID :one
SELECT *
FROM orders
WHERE id = $1;
-- name: DeleteOrder :one
DELETE FROM orders
WHERE id = $1
RETURNING *;
-- name: CreateUser :one
INSERT INTO users(username, email, password, is_admin)
VALUES ($1, $2, $3, $4)
RETURNING *;
-- name: FindUserByID :one
SELECT *
FROM users
WHERE id = $1;
-- name: FindUserByEmail :one
SELECT *
FROM users
WHERE email = $1;
-- name: UpdateUser :one
UPDATE users
SET username = $2,
    email = $3,
    password = $4
WHERE id = $1
RETURNING *;
-- name: DeleteUser :one
DELETE FROM users
WHERE id = $1
RETURNING *;
