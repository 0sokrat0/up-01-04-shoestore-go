// Package order stores orders and their items in PostgreSQL.
package order

import (
	"context"
	"fmt"
	"time"

	"shoestore/internal/entity"
	"shoestore/internal/repo/persistent/order/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// lastPickupCode is the code before the first one, 901, in an empty table.
const lastPickupCode = 900

// Orders stores orders.
type Orders struct{ DB *pgxpool.Pool }

func date(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

// List returns all orders with their items, ordered by number.
func (r Orders) List(ctx context.Context) ([]entity.Order, error) {
	q := db.New(r.DB)
	rows, err := q.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("query orders: %w", err)
	}
	items, err := q.Items(ctx)
	if err != nil {
		return nil, fmt.Errorf("query order items: %w", err)
	}

	orders := make([]entity.Order, len(rows))
	index := make(map[int32]int, len(rows))
	for i, row := range rows {
		orders[i] = entity.Order{
			ID: int(row.OrderID), StatusID: int(row.OrderStatusID), Status: row.Status,
			PickupPointID: int(row.PickupPointID), Address: row.Address,
			OrderedOn: row.OrderedOn.Time, DeliverOn: row.DeliverOn.Time, PickupCode: int(row.PickupCode),
		}
		index[row.OrderID] = i
	}
	for _, item := range items {
		if i, ok := index[item.OrderID]; ok {
			orders[i].Lines = append(orders[i].Lines, entity.OrderLine{Article: item.Article, Quantity: int(item.Quantity)})
		}
	}
	return orders, nil
}

// Save adds the order, or updates it when data.ID is not zero.
func (r Orders) Save(ctx context.Context, data entity.OrderData) error {
	return pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		q := db.New(tx)
		orderID := int32(data.ID)
		if data.ID == 0 {
			id, err := q.Insert(ctx, db.InsertParams{
				OrderedOn: date(data.OrderedOn), DeliverOn: date(data.DeliverOn),
				PickupPointID: int32(data.PickupPointID), UserID: int32(data.UserID),
				LastPickupCode: lastPickupCode, OrderStatusID: int32(data.StatusID),
			})
			if err != nil {
				return fmt.Errorf("insert order: %w", err)
			}
			orderID = id
		} else {
			changed, err := q.Update(ctx, db.UpdateParams{
				OrderID: orderID, OrderedOn: date(data.OrderedOn), DeliverOn: date(data.DeliverOn),
				PickupPointID: int32(data.PickupPointID), OrderStatusID: int32(data.StatusID),
			})
			if err != nil {
				return fmt.Errorf("update order: %w", err)
			}
			if changed == 0 {
				return entity.ErrNotFound
			}
			if err := q.DeleteItems(ctx, orderID); err != nil {
				return fmt.Errorf("delete order items: %w", err)
			}
		}
		for _, line := range data.Lines {
			err := q.InsertItem(ctx, db.InsertItemParams{OrderID: orderID, Article: line.Article, Quantity: int32(line.Quantity)})
			if err != nil {
				return fmt.Errorf("insert order item: %w", err)
			}
		}
		return nil
	})
}

// Delete removes the order; its items are removed by the database.
func (r Orders) Delete(ctx context.Context, id int) error {
	if err := db.New(r.DB).Delete(ctx, int32(id)); err != nil {
		return fmt.Errorf("delete order: %w", err)
	}
	return nil
}

// Articles returns the set of all product articles.
func (r Orders) Articles(ctx context.Context) (map[string]bool, error) {
	articles, err := db.New(r.DB).Articles(ctx)
	if err != nil {
		return nil, fmt.Errorf("query articles: %w", err)
	}
	known := make(map[string]bool, len(articles))
	for _, article := range articles {
		known[article] = true
	}
	return known, nil
}
