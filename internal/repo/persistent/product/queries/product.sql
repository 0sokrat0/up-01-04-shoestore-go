-- name: List :many
SELECT p.article, p.title, coalesce(p.description, '')::text AS description, coalesce(p.photo, '')::text AS photo,
       (p.price * 100)::bigint AS price_kopecks, p.discount,
       p.category_id, c.title AS category, p.manufacturer_id, m.title AS manufacturer,
       p.supplier_id, s.title AS supplier, p.unit_id, u.title AS unit
FROM product p
JOIN category c ON c.category_id = p.category_id
JOIN manufacturer m ON m.manufacturer_id = p.manufacturer_id
JOIN supplier s ON s.supplier_id = p.supplier_id
JOIN unit u ON u.unit_id = p.unit_id
ORDER BY p.article;

-- name: ByArticle :one
SELECT p.article, p.title, coalesce(p.description, '')::text AS description, coalesce(p.photo, '')::text AS photo,
       (p.price * 100)::bigint AS price_kopecks, p.discount,
       p.category_id, c.title AS category, p.manufacturer_id, m.title AS manufacturer,
       p.supplier_id, s.title AS supplier, p.unit_id, u.title AS unit
FROM product p
JOIN category c ON c.category_id = p.category_id
JOIN manufacturer m ON m.manufacturer_id = p.manufacturer_id
JOIN supplier s ON s.supplier_id = p.supplier_id
JOIN unit u ON u.unit_id = p.unit_id
WHERE p.article = $1;

-- name: Sizes :many
SELECT article, size, quantity FROM product_size ORDER BY article, size;

-- name: ArticleExists :one
SELECT EXISTS (SELECT 1 FROM product WHERE article = $1);

-- name: InOrders :one
SELECT EXISTS (SELECT 1 FROM order_item WHERE article = $1);

-- name: Insert :exec
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo)
VALUES (@article, @title, @unit_id, sqlc.arg(price_kopecks)::bigint / 100.0, @supplier_id, @manufacturer_id, @category_id,
        @discount, sqlc.arg(description)::text, nullif(@photo::text, ''));

-- name: Update :execrows
UPDATE product
SET title = @title, unit_id = @unit_id, price = sqlc.arg(price_kopecks)::bigint / 100.0, supplier_id = @supplier_id,
    manufacturer_id = @manufacturer_id, category_id = @category_id, discount = @discount,
    description = sqlc.arg(description)::text, photo = coalesce(nullif(@photo::text, ''), photo)
WHERE article = @article;

-- name: DeleteSizes :exec
DELETE FROM product_size WHERE article = $1;

-- name: InsertSize :exec
INSERT INTO product_size (article, size, quantity) VALUES ($1, $2, $3);

-- name: Delete :exec
DELETE FROM product WHERE article = $1;
