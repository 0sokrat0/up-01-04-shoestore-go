package repo

import (
	"context"
	"database/sql"
	"fmt"

	"shoestore/internal/entity"
)

// LookupRepo reads the drop-down lists from the database.
type LookupRepo struct {
	db *sql.DB
}

// NewLookups creates the repository of drop-down lists.
func NewLookups(db *sql.DB) *LookupRepo { return &LookupRepo{db: db} }

// All returns the contents of all drop-down lists.
func (r *LookupRepo) All(ctx context.Context) (*entity.Lookups, error) {
	var lookups entity.Lookups
	var err error

	if lookups.Categories, err = r.categories(ctx); err != nil {
		return nil, err
	}
	lists := []struct {
		target *[]entity.Option
		query  string
	}{
		{&lookups.Manufacturers, `SELECT manufacturer_id, title FROM manufacturer ORDER BY title`},
		{&lookups.Suppliers, `SELECT supplier_id, title FROM supplier ORDER BY title`},
		{&lookups.Units, `SELECT unit_id, title FROM unit ORDER BY title`},
		{&lookups.Statuses, `SELECT order_status_id, title FROM order_status ORDER BY title`},
		{&lookups.PickupPoints, `
SELECT pickup_point_id, postal_code + ', ' + city + ', ' + street + ISNULL(', ' + house, '')
FROM pickup_point ORDER BY pickup_point_id`},
	}
	for _, list := range lists {
		if *list.target, err = r.options(ctx, list.query); err != nil {
			return nil, err
		}
	}
	return &lookups, nil
}

func (r *LookupRepo) options(ctx context.Context, query string) ([]entity.Option, error) {
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query options: %w", err)
	}
	defer rows.Close()

	var options []entity.Option
	for rows.Next() {
		var option entity.Option
		if err := rows.Scan(&option.ID, &option.Title); err != nil {
			return nil, fmt.Errorf("scan option: %w", err)
		}
		options = append(options, option)
	}
	return options, rows.Err()
}

func (r *LookupRepo) categories(ctx context.Context) ([]entity.CategoryOption, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT category_id, title, size_from, size_to FROM category ORDER BY title`)
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()

	var categories []entity.CategoryOption
	for rows.Next() {
		var category entity.CategoryOption
		if err := rows.Scan(&category.ID, &category.Title, &category.SizeFrom, &category.SizeTo); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}
