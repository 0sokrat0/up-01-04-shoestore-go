-- name: List :many
SELECT o.order_id, o.order_status_id, st.title AS status, o.pickup_point_id,
       (pp.postal_code || ', ' || pp.city || ', ' || pp.street || coalesce(', ' || pp.house, ''))::text AS address,
       o.ordered_on, o.deliver_on, o.pickup_code
FROM customer_order o
JOIN order_status st ON st.order_status_id = o.order_status_id
JOIN pickup_point pp ON pp.pickup_point_id = o.pickup_point_id
ORDER BY o.order_id;

-- name: Items :many
SELECT order_id, article, quantity FROM order_item ORDER BY order_id, article;

-- name: Insert :one
INSERT INTO customer_order (ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id)
VALUES (@ordered_on, @deliver_on, @pickup_point_id, @user_id,
        (SELECT coalesce(max(pickup_code), @last_pickup_code::int) + 1 FROM customer_order), @order_status_id)
RETURNING order_id;

-- name: Update :execrows
UPDATE customer_order
SET ordered_on = @ordered_on, deliver_on = @deliver_on, pickup_point_id = @pickup_point_id, order_status_id = @order_status_id
WHERE order_id = @order_id;

-- name: DeleteItems :exec
DELETE FROM order_item WHERE order_id = $1;

-- name: InsertItem :exec
INSERT INTO order_item (order_id, article, quantity) VALUES ($1, $2, $3);

-- name: Delete :exec
DELETE FROM customer_order WHERE order_id = $1;

-- name: Articles :many
SELECT article FROM product;
