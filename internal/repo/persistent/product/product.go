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

type Products struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func New(pool *pgxpool.Pool) *Products { return &Products{pool: pool, queries: db.New(pool)} }

func (r *Products) List(ctx context.Context) ([]entity.Product, error) {
	q := r.queries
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

func (r *Products) ByArticle(ctx context.Context, article string) (*entity.Product, error) {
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

func (r *Products) InOrders(ctx context.Context, article string) (bool, error) {
	found, err := r.queries.InOrders(ctx, article)
	if err != nil {
		return false, fmt.Errorf("check order items: %w", err)
	}
	return found, nil
}

func (r *Products) Save(ctx context.Context, data entity.ProductData, isNew bool) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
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

func (r *Products) Delete(ctx context.Context, article string) error {
	if err := r.queries.Delete(ctx, article); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}
