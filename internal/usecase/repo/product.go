package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"shoestore/internal/entity"
)

// ProductRepo stores products in the database.
type ProductRepo struct {
	db *sql.DB
}

// NewProducts creates the product repository.
func NewProducts(db *sql.DB) *ProductRepo { return &ProductRepo{db: db} }

const productSelect = `
SELECT p.article, p.title, ISNULL(p.description, ''), ISNULL(p.photo, ''),
       CAST(p.price * 100 AS bigint), p.discount,
       p.category_id, c.title, p.manufacturer_id, m.title,
       p.supplier_id, sp.title, p.unit_id, u.title
FROM product p
JOIN category c ON c.category_id = p.category_id
JOIN manufacturer m ON m.manufacturer_id = p.manufacturer_id
JOIN supplier sp ON sp.supplier_id = p.supplier_id
JOIN unit u ON u.unit_id = p.unit_id`

type scanner interface {
	Scan(dest ...any) error
}

func scanProduct(row scanner) (entity.Product, error) {
	var p entity.Product
	err := row.Scan(&p.Article, &p.Title, &p.Description, &p.Photo, &p.PriceKopecks, &p.Discount,
		&p.CategoryID, &p.Category, &p.ManufacturerID, &p.Manufacturer,
		&p.SupplierID, &p.Supplier, &p.UnitID, &p.Unit)
	return p, err
}

// List returns all products ordered by article.
func (r *ProductRepo) List(ctx context.Context) ([]entity.Product, error) {
	rows, err := r.db.QueryContext(ctx, productSelect+` ORDER BY p.article`)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	var products []entity.Product
	index := make(map[string]int)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		index[p.Article] = len(products)
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read products: %w", err)
	}
	return products, r.addSizes(ctx, products, index)
}

func (r *ProductRepo) addSizes(ctx context.Context, products []entity.Product, index map[string]int) error {
	rows, err := r.db.QueryContext(ctx, `SELECT article, size, quantity FROM product_size ORDER BY article, size`)
	if err != nil {
		return fmt.Errorf("query sizes: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var article string
		var size entity.SizeStock
		if err := rows.Scan(&article, &size.Size, &size.Quantity); err != nil {
			return fmt.Errorf("scan size: %w", err)
		}
		if i, ok := index[article]; ok {
			products[i].Sizes = append(products[i].Sizes, size)
			products[i].Stock += size.Quantity
		}
	}
	return rows.Err()
}

// ByArticle returns the product with the article, or entity.ErrNotFound.
func (r *ProductRepo) ByArticle(ctx context.Context, article string) (*entity.Product, error) {
	p, err := scanProduct(r.db.QueryRowContext(ctx, productSelect+` WHERE p.article = @p1`, article))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find product: %w", err)
	}
	return &p, nil
}

// InOrders reports whether any order contains the product.
func (r *ProductRepo) InOrders(ctx context.Context, article string) (bool, error) {
	var found bool
	const query = `SELECT CASE WHEN EXISTS (SELECT 1 FROM order_item WHERE article = @p1) THEN 1 ELSE 0 END`
	if err := r.db.QueryRowContext(ctx, query, article).Scan(&found); err != nil {
		return false, fmt.Errorf("check order items: %w", err)
	}
	return found, nil
}

// Save adds a new product or updates an existing one together with its sizes.
func (r *ProductRepo) Save(ctx context.Context, data entity.ProductData, isNew bool) error {
	return inTx(ctx, r.db, func(tx *sql.Tx) error {
		if isNew {
			if err := insertProduct(ctx, tx, data); err != nil {
				return err
			}
		} else if err := updateProduct(ctx, tx, data); err != nil {
			return err
		}
		return replaceSizes(ctx, tx, data.Article, data.Sizes)
	})
}

func insertProduct(ctx context.Context, tx *sql.Tx, d entity.ProductData) error {
	var exists bool
	const check = `SELECT CASE WHEN EXISTS (SELECT 1 FROM product WHERE article = @p1) THEN 1 ELSE 0 END`
	if err := tx.QueryRowContext(ctx, check, d.Article).Scan(&exists); err != nil {
		return fmt.Errorf("check article: %w", err)
	}
	if exists {
		return entity.ErrArticleTaken
	}
	const query = `
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo)
VALUES (@p1, @p2, @p3, @p4 / 100.0, @p5, @p6, @p7, @p8, @p9, NULLIF(@p10, ''))`
	_, err := tx.ExecContext(ctx, query, d.Article, d.Title, d.UnitID, d.PriceKopecks, d.SupplierID,
		d.ManufacturerID, d.CategoryID, d.Discount, d.Description, d.Photo)
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}
	return nil
}

func updateProduct(ctx context.Context, tx *sql.Tx, d entity.ProductData) error {
	const query = `
UPDATE product
SET title = @p2, unit_id = @p3, price = @p4 / 100.0, supplier_id = @p5, manufacturer_id = @p6,
    category_id = @p7, discount = @p8, description = @p9, photo = ISNULL(NULLIF(@p10, ''), photo)
WHERE article = @p1`
	result, err := tx.ExecContext(ctx, query, d.Article, d.Title, d.UnitID, d.PriceKopecks, d.SupplierID,
		d.ManufacturerID, d.CategoryID, d.Discount, d.Description, d.Photo)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func replaceSizes(ctx context.Context, tx *sql.Tx, article string, sizes []entity.SizeStock) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM product_size WHERE article = @p1`, article); err != nil {
		return fmt.Errorf("delete sizes: %w", err)
	}
	for _, size := range sizes {
		_, err := tx.ExecContext(ctx, `INSERT INTO product_size (article, size, quantity) VALUES (@p1, @p2, @p3)`,
			article, size.Size, size.Quantity)
		if err != nil {
			return fmt.Errorf("insert size: %w", err)
		}
	}
	return nil
}

// Delete removes the product; its sizes are removed by the database.
func (r *ProductRepo) Delete(ctx context.Context, article string) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM product WHERE article = @p1`, article); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}
