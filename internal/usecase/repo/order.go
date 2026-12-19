package repo

import (
	"context"
	"database/sql"
	"fmt"

	"shoestore/internal/entity"
)

// firstPickupCode is the pickup code of the first order of an empty database.
const firstPickupCode = 901

// OrderRepo stores orders in the database.
type OrderRepo struct {
	db *sql.DB
}

// NewOrders creates the order repository.
func NewOrders(db *sql.DB) *OrderRepo { return &OrderRepo{db: db} }

// List returns all orders with their items, ordered by number.
func (r *OrderRepo) List(ctx context.Context) ([]entity.Order, error) {
	const query = `
SELECT o.order_id, o.order_status_id, st.title, o.pickup_point_id,
       pp.postal_code + ', ' + pp.city + ', ' + pp.street + ISNULL(', ' + pp.house, ''),
       o.ordered_on, o.deliver_on, o.pickup_code
FROM customer_order o
JOIN order_status st ON st.order_status_id = o.order_status_id
JOIN pickup_point pp ON pp.pickup_point_id = o.pickup_point_id
ORDER BY o.order_id`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query orders: %w", err)
	}
	defer rows.Close()

	var orders []entity.Order
	index := make(map[int]int)
	for rows.Next() {
		var o entity.Order
		err := rows.Scan(&o.ID, &o.StatusID, &o.Status, &o.PickupPointID, &o.Address, &o.OrderedOn, &o.DeliverOn, &o.PickupCode)
		if err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		index[o.ID] = len(orders)
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read orders: %w", err)
	}
	return orders, r.addLines(ctx, orders, index)
}

func (r *OrderRepo) addLines(ctx context.Context, orders []entity.Order, index map[int]int) error {
	rows, err := r.db.QueryContext(ctx, `SELECT order_id, article, quantity FROM order_item ORDER BY order_id, article`)
	if err != nil {
		return fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var orderID int
		var line entity.OrderLine
		if err := rows.Scan(&orderID, &line.Article, &line.Quantity); err != nil {
			return fmt.Errorf("scan order item: %w", err)
		}
		if i, ok := index[orderID]; ok {
			orders[i].Lines = append(orders[i].Lines, line)
		}
	}
	return rows.Err()
}

// Save adds the order, or updates it when data.ID is not zero.
func (r *OrderRepo) Save(ctx context.Context, data entity.OrderData) error {
	return inTx(ctx, r.db, func(tx *sql.Tx) error {
		orderID := data.ID
		if orderID == 0 {
			var err error
			if orderID, err = insertOrder(ctx, tx, data); err != nil {
				return err
			}
		} else {
			if err := updateOrder(ctx, tx, data); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM order_item WHERE order_id = @p1`, orderID); err != nil {
				return fmt.Errorf("delete order items: %w", err)
			}
		}
		for _, line := range data.Lines {
			_, err := tx.ExecContext(ctx, `INSERT INTO order_item (order_id, article, quantity) VALUES (@p1, @p2, @p3)`,
				orderID, line.Article, line.Quantity)
			if err != nil {
				return fmt.Errorf("insert order item: %w", err)
			}
		}
		return nil
	})
}

func insertOrder(ctx context.Context, tx *sql.Tx, d entity.OrderData) (int, error) {
	const query = `
INSERT INTO customer_order (ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id)
OUTPUT INSERTED.order_id
VALUES (@p1, @p2, @p3, @p4, (SELECT ISNULL(MAX(pickup_code), @p5) + 1 FROM customer_order), @p6)`

	var id int
	err := tx.QueryRowContext(ctx, query, d.OrderedOn, d.DeliverOn, d.PickupPointID, d.UserID,
		firstPickupCode-1, d.StatusID).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert order: %w", err)
	}
	return id, nil
}

func updateOrder(ctx context.Context, tx *sql.Tx, d entity.OrderData) error {
	const query = `
UPDATE customer_order
SET ordered_on = @p2, deliver_on = @p3, pickup_point_id = @p4, order_status_id = @p5
WHERE order_id = @p1`

	result, err := tx.ExecContext(ctx, query, d.ID, d.OrderedOn, d.DeliverOn, d.PickupPointID, d.StatusID)
	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return entity.ErrNotFound
	}
	return nil
}

// Delete removes the order; its items are removed by the database.
func (r *OrderRepo) Delete(ctx context.Context, id int) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM customer_order WHERE order_id = @p1`, id); err != nil {
		return fmt.Errorf("delete order: %w", err)
	}
	return nil
}

// Articles returns the set of all product articles.
func (r *OrderRepo) Articles(ctx context.Context) (map[string]bool, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT article FROM product`)
	if err != nil {
		return nil, fmt.Errorf("query articles: %w", err)
	}
	defer rows.Close()

	known := make(map[string]bool)
	for rows.Next() {
		var article string
		if err := rows.Scan(&article); err != nil {
			return nil, fmt.Errorf("scan article: %w", err)
		}
		known[article] = true
	}
	return known, rows.Err()
}
