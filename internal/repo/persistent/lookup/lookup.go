// Package lookup reads the contents of the drop-down lists from PostgreSQL.
package lookup

import (
	"context"
	"fmt"

	"shoestore/internal/entity"
	"shoestore/internal/repo/persistent/lookup/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Lookups struct{ queries *db.Queries }

func New(pool *pgxpool.Pool) *Lookups { return &Lookups{queries: db.New(pool)} }

func (r *Lookups) All(ctx context.Context) (*entity.Lookups, error) {
	q := r.queries
	categories, err := q.Categories(ctx)
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	manufacturers, err := q.Manufacturers(ctx)
	if err != nil {
		return nil, fmt.Errorf("query manufacturers: %w", err)
	}
	suppliers, err := q.Suppliers(ctx)
	if err != nil {
		return nil, fmt.Errorf("query suppliers: %w", err)
	}
	units, err := q.Units(ctx)
	if err != nil {
		return nil, fmt.Errorf("query units: %w", err)
	}
	statuses, err := q.Statuses(ctx)
	if err != nil {
		return nil, fmt.Errorf("query statuses: %w", err)
	}
	points, err := q.PickupPoints(ctx)
	if err != nil {
		return nil, fmt.Errorf("query pickup points: %w", err)
	}

	lookups := &entity.Lookups{}
	for _, c := range categories {
		lookups.Categories = append(lookups.Categories, entity.CategoryOption{
			Option: entity.Option{ID: int(c.CategoryID), Title: c.Title}, SizeFrom: int(c.SizeFrom), SizeTo: int(c.SizeTo)})
	}
	for _, o := range manufacturers {
		lookups.Manufacturers = append(lookups.Manufacturers, entity.Option{ID: int(o.ID), Title: o.Title})
	}
	for _, o := range suppliers {
		lookups.Suppliers = append(lookups.Suppliers, entity.Option{ID: int(o.ID), Title: o.Title})
	}
	for _, o := range units {
		lookups.Units = append(lookups.Units, entity.Option{ID: int(o.ID), Title: o.Title})
	}
	for _, o := range statuses {
		lookups.Statuses = append(lookups.Statuses, entity.Option{ID: int(o.ID), Title: o.Title})
	}
	for _, o := range points {
		lookups.PickupPoints = append(lookups.PickupPoints, entity.Option{ID: int(o.ID), Title: o.Title})
	}
	return lookups, nil
}
