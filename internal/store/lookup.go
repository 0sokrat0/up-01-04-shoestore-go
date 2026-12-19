package store

import (
	"context"
	"fmt"
)

// Option is an item of a drop-down list.
type Option struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// CategoryOption is a category together with its range of sizes.
type CategoryOption struct {
	Option
	SizeFrom int `json:"sizeFrom"`
	SizeTo   int `json:"sizeTo"`
}

// Lookups holds the contents of all drop-down lists.
type Lookups struct {
	Categories    []CategoryOption `json:"categories"`
	Manufacturers []Option         `json:"manufacturers"`
	Suppliers     []Option         `json:"suppliers"`
	Units         []Option         `json:"units"`
	Statuses      []Option         `json:"statuses"`
	PickupPoints  []Option         `json:"pickupPoints"`
}

// Lookups returns the contents of all drop-down lists.
func (s *Store) Lookups(ctx context.Context) (*Lookups, error) {
	var lookups Lookups
	var err error

	if lookups.Categories, err = s.categories(ctx); err != nil {
		return nil, err
	}
	lists := []struct {
		target *[]Option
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
		if *list.target, err = s.options(ctx, list.query); err != nil {
			return nil, err
		}
	}
	return &lookups, nil
}

func (s *Store) options(ctx context.Context, query string) ([]Option, error) {
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query options: %w", err)
	}
	defer rows.Close()

	options := []Option{}
	for rows.Next() {
		var option Option
		if err := rows.Scan(&option.ID, &option.Title); err != nil {
			return nil, fmt.Errorf("scan option: %w", err)
		}
		options = append(options, option)
	}
	return options, rows.Err()
}

func (s *Store) categories(ctx context.Context) ([]CategoryOption, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT category_id, title, size_from, size_to FROM category ORDER BY title`)
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()

	categories := []CategoryOption{}
	for rows.Next() {
		var category CategoryOption
		if err := rows.Scan(&category.ID, &category.Title, &category.SizeFrom, &category.SizeTo); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}
