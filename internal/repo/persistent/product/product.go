// Package product stores products and their sizes in PostgreSQL.
package product

import (
	"context"
	"fmt"

	"shoestore/internal/entity"
	"shoestore/internal/repo/persistent/product/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Products stores products.
type Products struct{ DB *pgxpool.Pool }

// List returns all products ordered by article, with their sizes.
func (r Products) List(ctx context.Context) ([]entity.Product, error) {
	q := db.New(r.DB)
	rows, err := q.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	sizes, err := q.Sizes(ctx)
	if err != nil {
		return nil, fmt.Errorf("query sizes: %w", err)
	}

	products := make([]entity.Product, len(rows))
	index := make(map[string]int, len(rows))
	for i, row := range rows {
		products[i] = entity.Product{
			Article: row.Article, Title: row.Title, Description: row.Description, Photo: row.Photo,
			PriceKopecks: row.PriceKopecks, Discount: int(row.Discount),
			CategoryID: int(row.CategoryID), Category: row.Category,
			ManufacturerID: int(row.ManufacturerID), Manufacturer: row.Manufacturer,
			SupplierID: int(row.SupplierID), Supplier: row.Supplier,
			UnitID: int(row.UnitID), Unit: row.Unit,
		}
		index[row.Article] = i
	}
	for _, size := range sizes {
		if i, ok := index[size.Article]; ok {
			products[i].Sizes = append(products[i].Sizes, entity.SizeStock{Size: int(size.Size), Quantity: int(size.Quantity)})
			products[i].Stock += int(size.Quantity)
		}
	}
	return products, nil
}

// ByArticle returns the product with the article, or entity.ErrNotFound.
func (r Products) ByArticle(ctx context.Context, article string) (*entity.Product, error) {
	products, err := r.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range products {
		if products[i].Article == article {
			return &products[i], nil
		}
	}
	return nil, entity.ErrNotFound
}

// InOrders reports whether any order contains the product.
func (r Products) InOrders(ctx context.Context, article string) (bool, error) {
	found, err := db.New(r.DB).InOrders(ctx, article)
	if err != nil {
		return false, fmt.Errorf("check order items: %w", err)
	}
	return found, nil
}

// Save adds a new product or updates an existing one together with its sizes.
func (r Products) Save(ctx context.Context, data entity.ProductData, isNew bool) error {
	return pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		q := db.New(tx)
		if isNew {
			if err := insert(ctx, q, data); err != nil {
				return err
			}
		} else if err := update(ctx, q, data); err != nil {
			return err
		}
		return replaceSizes(ctx, q, data)
	})
}

func insert(ctx context.Context, q *db.Queries, d entity.ProductData) error {
	taken, err := q.ArticleExists(ctx, d.Article)
	if err != nil {
		return fmt.Errorf("check article: %w", err)
	}
	if taken {
		return entity.ErrArticleTaken
	}
	err = q.Insert(ctx, db.InsertParams{
		Article: d.Article, Title: d.Title, UnitID: int32(d.UnitID), PriceKopecks: d.PriceKopecks,
		SupplierID: int32(d.SupplierID), ManufacturerID: int32(d.ManufacturerID), CategoryID: int32(d.CategoryID),
		Discount: int16(d.Discount), Description: d.Description, Photo: d.Photo,
	})
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}
	return nil
}

func update(ctx context.Context, q *db.Queries, d entity.ProductData) error {
	changed, err := q.Update(ctx, db.UpdateParams{
		Article: d.Article, Title: d.Title, UnitID: int32(d.UnitID), PriceKopecks: d.PriceKopecks,
		SupplierID: int32(d.SupplierID), ManufacturerID: int32(d.ManufacturerID), CategoryID: int32(d.CategoryID),
		Discount: int16(d.Discount), Description: d.Description, Photo: d.Photo,
	})
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	if changed == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func replaceSizes(ctx context.Context, q *db.Queries, d entity.ProductData) error {
	if err := q.DeleteSizes(ctx, d.Article); err != nil {
		return fmt.Errorf("delete sizes: %w", err)
	}
	for _, size := range d.Sizes {
		err := q.InsertSize(ctx, db.InsertSizeParams{Article: d.Article, Size: int16(size.Size), Quantity: int32(size.Quantity)})
		if err != nil {
			return fmt.Errorf("insert size: %w", err)
		}
	}
	return nil
}

// Delete removes the product; its sizes are removed by the database.
func (r Products) Delete(ctx context.Context, article string) error {
	if err := db.New(r.DB).Delete(ctx, article); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}
