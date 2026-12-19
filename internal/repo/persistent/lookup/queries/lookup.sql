-- name: Categories :many
SELECT category_id, title, size_from, size_to FROM category ORDER BY title;

-- name: Manufacturers :many
SELECT manufacturer_id AS id, title FROM manufacturer ORDER BY title;

-- name: Suppliers :many
SELECT supplier_id AS id, title FROM supplier ORDER BY title;

-- name: Units :many
SELECT unit_id AS id, title FROM unit ORDER BY title;

-- name: Statuses :many
SELECT order_status_id AS id, title FROM order_status ORDER BY title;

-- name: PickupPoints :many
SELECT pickup_point_id AS id,
       (postal_code || ', ' || city || ', ' || street || coalesce(', ' || house, ''))::text AS title
FROM pickup_point ORDER BY pickup_point_id;
