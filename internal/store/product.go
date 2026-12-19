package store

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// discountThreshold is the discount in percent above which a product is
// highlighted, as the style guide requires.
const discountThreshold = 15

// Sort orders of the product list.
const (
	SortNone      = ""
	SortStockAsc  = "asc"
	SortStockDesc = "desc"
)

// AllSuppliers is the filter value that disables the supplier filter.
const AllSuppliers = "Все поставщики"

// SizeStock is the stock of one size of a product.
type SizeStock struct {
	Size     int `json:"size"`
	Quantity int `json:"quantity"`
}

// Product is a product with the titles of its reference data.
type Product struct {
	Article        string      `json:"article"`
	Title          string      `json:"title"`
	Description    string      `json:"description"`
	Photo          string      `json:"photo"`
	PriceKopecks   int64       `json:"priceKopecks"`
	Discount       int         `json:"discount"`
	CategoryID     int         `json:"categoryId"`
	Category       string      `json:"category"`
	ManufacturerID int         `json:"manufacturerId"`
	Manufacturer   string      `json:"manufacturer"`
	SupplierID     int         `json:"supplierId"`
	Supplier       string      `json:"supplier"`
	UnitID         int         `json:"unitId"`
	Unit           string      `json:"unit"`
	Stock          int         `json:"stock"`
	Sizes          []SizeStock `json:"sizes"`
}

// DiscountedKopecks returns the price with the discount applied.
func (p *Product) DiscountedKopecks() int64 {
	return (p.PriceKopecks*int64(100-p.Discount) + 50) / 100
}

// IsBigDiscount reports whether the product is highlighted by its discount.
func (p *Product) IsBigDiscount() bool { return p.Discount > discountThreshold }

// Query describes how the product list is searched, filtered and sorted.
type Query struct {
	Search   string `json:"search"`
	Supplier string `json:"supplier"`
	Sort     string `json:"sort"`
}

// FilterProducts applies q to products. Search, filter and sort work
// together, and the input slice is left unchanged.
func FilterProducts(products []Product, q Query) []Product {
	search := strings.ToLower(strings.TrimSpace(q.Search))
	var result []Product
	for _, p := range products {
		if search != "" && !strings.Contains(searchText(&p), search) {
			continue
		}
		if q.Supplier != "" && q.Supplier != AllSuppliers && p.Supplier != q.Supplier {
			continue
		}
		result = append(result, p)
	}
	switch q.Sort {
	case SortStockAsc:
		slices.SortStableFunc(result, func(a, b Product) int { return a.Stock - b.Stock })
	case SortStockDesc:
		slices.SortStableFunc(result, func(a, b Product) int { return b.Stock - a.Stock })
	}
	return result
}

// searchText joins all text data of a product that the search looks at.
func searchText(p *Product) string {
	parts := []string{p.Article, p.Title, p.Category, p.Description, p.Manufacturer, p.Supplier, p.Unit}
	return strings.ToLower(strings.Join(parts, " "))
}

// Products returns all products ordered by article.
func (s *Store) Products(ctx context.Context) ([]Product, error) {
	const query = `
SELECT p.article, p.title, ISNULL(p.description, ''), ISNULL(p.photo, ''),
       CAST(p.price * 100 AS bigint), p.discount,
       p.category_id, c.title, p.manufacturer_id, m.title,
       p.supplier_id, sp.title, p.unit_id, u.title
FROM product p
JOIN category c ON c.category_id = p.category_id
JOIN manufacturer m ON m.manufacturer_id = p.manufacturer_id
JOIN supplier sp ON sp.supplier_id = p.supplier_id
JOIN unit u ON u.unit_id = p.unit_id
ORDER BY p.article`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	var products []Product
	index := make(map[string]int)
	for rows.Next() {
		var p Product
		err := rows.Scan(&p.Article, &p.Title, &p.Description, &p.Photo, &p.PriceKopecks, &p.Discount,
			&p.CategoryID, &p.Category, &p.ManufacturerID, &p.Manufacturer,
			&p.SupplierID, &p.Supplier, &p.UnitID, &p.Unit)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		p.Sizes = []SizeStock{}
		index[p.Article] = len(products)
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read products: %w", err)
	}

	if err := s.addSizes(ctx, products, index); err != nil {
		return nil, err
	}
	return products, nil
}

func (s *Store) addSizes(ctx context.Context, products []Product, index map[string]int) error {
	rows, err := s.db.QueryContext(ctx, `SELECT article, size, quantity FROM product_size ORDER BY article, size`)
	if err != nil {
		return fmt.Errorf("query sizes: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var article string
		var size SizeStock
		if err := rows.Scan(&article, &size.Size, &size.Quantity); err != nil {
			return fmt.Errorf("scan size: %w", err)
		}
		i, ok := index[article]
		if !ok {
			continue
		}
		products[i].Sizes = append(products[i].Sizes, size)
		products[i].Stock += size.Quantity
	}
	return rows.Err()
}

// ProductInput is the data of the product form exactly as the user typed it.
type ProductInput struct {
	Article        string          `json:"article"`
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	CategoryID     int             `json:"categoryId"`
	ManufacturerID int             `json:"manufacturerId"`
	SupplierID     int             `json:"supplierId"`
	UnitID         int             `json:"unitId"`
	Price          string          `json:"price"`
	Discount       string          `json:"discount"`
	Sizes          []SizeTextInput `json:"sizes"`
}

// SizeTextInput is the quantity of one size as the user typed it.
type SizeTextInput struct {
	Size     int    `json:"size"`
	Quantity string `json:"quantity"`
}

// SaveProduct adds a new product or updates an existing one. A non-empty
// photo replaces the stored file name.
func (s *Store) SaveProduct(ctx context.Context, in ProductInput, isNew bool, photo string) error {
	article := strings.TrimSpace(in.Article)
	title := strings.TrimSpace(in.Title)
	if article == "" || title == "" {
		return inputErrorf("Заполните артикул и наименование товара.")
	}
	if in.CategoryID == 0 || in.ManufacturerID == 0 || in.SupplierID == 0 || in.UnitID == 0 {
		return inputErrorf("Выберите категорию, производителя, поставщика и единицу измерения из выпадающих списков.")
	}
	price, err := ParsePrice(in.Price)
	if err != nil {
		return err
	}
	discount, err := ParseDiscount(in.Discount)
	if err != nil {
		return err
	}
	sizes, err := parseSizes(in.Sizes)
	if err != nil {
		return err
	}

	return s.inTx(ctx, func(tx *sql.Tx) error {
		if isNew {
			if err := insertProduct(ctx, tx, article, title, in, price, discount, photo); err != nil {
				return err
			}
		} else if err := updateProduct(ctx, tx, article, title, in, price, discount, photo); err != nil {
			return err
		}
		return replaceSizes(ctx, tx, article, sizes)
	})
}

func parseSizes(inputs []SizeTextInput) ([]SizeStock, error) {
	sizes := make([]SizeStock, 0, len(inputs))
	for _, in := range inputs {
		quantity, err := strconv.Atoi(strings.TrimSpace(in.Quantity))
		if err != nil || quantity < 0 {
			return nil, inputErrorf("Количество для размера %d должно быть целым числом не меньше 0. Отрицательное количество недопустимо.", in.Size)
		}
		sizes = append(sizes, SizeStock{Size: in.Size, Quantity: quantity})
	}
	return sizes, nil
}

func insertProduct(ctx context.Context, tx *sql.Tx, article, title string, in ProductInput, price int64, discount int, photo string) error {
	var exists bool
	err := tx.QueryRowContext(ctx, `SELECT CASE WHEN EXISTS (SELECT 1 FROM product WHERE article = @p1) THEN 1 ELSE 0 END`, article).Scan(&exists)
	if err != nil {
		return fmt.Errorf("check article: %w", err)
	}
	if exists {
		return inputErrorf("Товар с таким артикулом уже есть. Укажите другой артикул.")
	}
	const query = `
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo)
VALUES (@p1, @p2, @p3, @p4 / 100.0, @p5, @p6, @p7, @p8, @p9, NULLIF(@p10, ''))`
	_, err = tx.ExecContext(ctx, query, article, title, in.UnitID, price, in.SupplierID, in.ManufacturerID,
		in.CategoryID, discount, strings.TrimSpace(in.Description), photo)
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}
	return nil
}

func updateProduct(ctx context.Context, tx *sql.Tx, article, title string, in ProductInput, price int64, discount int, photo string) error {
	const query = `
UPDATE product
SET title = @p2, unit_id = @p3, price = @p4 / 100.0, supplier_id = @p5, manufacturer_id = @p6,
    category_id = @p7, discount = @p8, description = @p9, photo = ISNULL(NULLIF(@p10, ''), photo)
WHERE article = @p1`
	_, err := tx.ExecContext(ctx, query, article, title, in.UnitID, price, in.SupplierID, in.ManufacturerID,
		in.CategoryID, discount, strings.TrimSpace(in.Description), photo)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	return nil
}

func replaceSizes(ctx context.Context, tx *sql.Tx, article string, sizes []SizeStock) error {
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

// PhotoOf returns the photo file name of the product, or "" if it has none.
func (s *Store) PhotoOf(ctx context.Context, article string) (string, error) {
	var photo string
	err := s.db.QueryRowContext(ctx, `SELECT ISNULL(photo, '') FROM product WHERE article = @p1`, article).Scan(&photo)
	if err != nil && err != sql.ErrNoRows {
		return "", fmt.Errorf("find photo: %w", err)
	}
	return photo, nil
}

// DeleteProduct removes a product that is not part of any order.
func (s *Store) DeleteProduct(ctx context.Context, article string) error {
	var title string
	var inOrders bool
	const query = `
SELECT title, CASE WHEN EXISTS (SELECT 1 FROM order_item WHERE article = @p1) THEN 1 ELSE 0 END
FROM product WHERE article = @p1`
	err := s.db.QueryRowContext(ctx, query, article).Scan(&title, &inOrders)
	if err == sql.ErrNoRows {
		return inputErrorf("Товара с артикулом «%s» уже нет в базе. Обновите список.", article)
	}
	if err != nil {
		return fmt.Errorf("find product: %w", err)
	}
	if inOrders {
		return inputErrorf("Товар «%s» (%s) есть в заказах, удалить его нельзя. Сначала измените или удалите эти заказы.", title, article)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM product WHERE article = @p1`, article); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}
