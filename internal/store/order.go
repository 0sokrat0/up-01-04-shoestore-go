package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// firstPickupCode is the pickup code of the first order of an empty database.
const firstPickupCode = 901

// Order is a customer order with the data shown in the order list.
type Order struct {
	ID            int    `json:"id"`
	Status        string `json:"status"`
	StatusID      int    `json:"statusId"`
	PickupPointID int    `json:"pickupPointId"`
	Address       string `json:"address"`
	OrderedOn     string `json:"orderedOn"`
	DeliverOn     string `json:"deliverOn"`
	PickupCode    int    `json:"pickupCode"`
	Articles      string `json:"articles"`
	Composition   string `json:"composition"`
}

// Orders returns all orders ordered by number.
func (s *Store) Orders(ctx context.Context) ([]Order, error) {
	const query = `
SELECT o.order_id, o.order_status_id, st.title, o.pickup_point_id,
       pp.postal_code + ', ' + pp.city + ', ' + pp.street + ISNULL(', ' + pp.house, ''),
       o.ordered_on, o.deliver_on, o.pickup_code
FROM customer_order o
JOIN order_status st ON st.order_status_id = o.order_status_id
JOIN pickup_point pp ON pp.pickup_point_id = o.pickup_point_id
ORDER BY o.order_id`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query orders: %w", err)
	}
	defer rows.Close()

	var orders []Order
	index := make(map[int]int)
	for rows.Next() {
		var o Order
		var orderedOn, deliverOn time.Time
		err := rows.Scan(&o.ID, &o.StatusID, &o.Status, &o.PickupPointID, &o.Address, &orderedOn, &deliverOn, &o.PickupCode)
		if err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		o.OrderedOn = orderedOn.Format(DateLayout)
		o.DeliverOn = deliverOn.Format(DateLayout)
		index[o.ID] = len(orders)
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read orders: %w", err)
	}
	return orders, s.addItems(ctx, orders, index)
}

func (s *Store) addItems(ctx context.Context, orders []Order, index map[int]int) error {
	rows, err := s.db.QueryContext(ctx, `SELECT order_id, article, quantity FROM order_item ORDER BY order_id, article`)
	if err != nil {
		return fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	articles := make([][]string, len(orders))
	compositions := make([][]string, len(orders))
	for rows.Next() {
		var orderID, quantity int
		var article string
		if err := rows.Scan(&orderID, &article, &quantity); err != nil {
			return fmt.Errorf("scan order item: %w", err)
		}
		i, ok := index[orderID]
		if !ok {
			continue
		}
		articles[i] = append(articles[i], article)
		compositions[i] = append(compositions[i], fmt.Sprintf("%s, %d", article, quantity))
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read order items: %w", err)
	}
	for i := range orders {
		orders[i].Articles = strings.Join(articles[i], ", ")
		orders[i].Composition = strings.Join(compositions[i], ", ")
	}
	return nil
}

// OrderInput is the data of the order form exactly as the user typed it.
type OrderInput struct {
	ID            int    `json:"id"`
	Composition   string `json:"composition"`
	StatusID      int    `json:"statusId"`
	PickupPointID int    `json:"pickupPointId"`
	OrderedOn     string `json:"orderedOn"`
	DeliverOn     string `json:"deliverOn"`
}

// SaveOrder adds an order of the given user, or updates the order with
// in.ID when it is not zero.
func (s *Store) SaveOrder(ctx context.Context, in OrderInput, userID int) error {
	known, err := s.articles(ctx)
	if err != nil {
		return err
	}
	lines, err := ParseComposition(in.Composition, known)
	if err != nil {
		return err
	}
	if in.StatusID == 0 || in.PickupPointID == 0 {
		return inputErrorf("Выберите статус заказа и адрес пункта выдачи из выпадающих списков.")
	}
	orderedOn, deliverOn, err := ParseDates(in.OrderedOn, in.DeliverOn)
	if err != nil {
		return err
	}

	return s.inTx(ctx, func(tx *sql.Tx) error {
		orderID := in.ID
		if orderID == 0 {
			var err error
			if orderID, err = insertOrder(ctx, tx, in, orderedOn, deliverOn, userID); err != nil {
				return err
			}
		} else {
			if err := updateOrder(ctx, tx, in, orderedOn, deliverOn); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM order_item WHERE order_id = @p1`, orderID); err != nil {
				return fmt.Errorf("delete order items: %w", err)
			}
		}
		for _, line := range lines {
			_, err := tx.ExecContext(ctx, `INSERT INTO order_item (order_id, article, quantity) VALUES (@p1, @p2, @p3)`,
				orderID, line.Article, line.Quantity)
			if err != nil {
				return fmt.Errorf("insert order item: %w", err)
			}
		}
		return nil
	})
}

func insertOrder(ctx context.Context, tx *sql.Tx, in OrderInput, orderedOn, deliverOn time.Time, userID int) (int, error) {
	const query = `
INSERT INTO customer_order (ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id)
OUTPUT INSERTED.order_id
VALUES (@p1, @p2, @p3, @p4, (SELECT ISNULL(MAX(pickup_code), @p5) + 1 FROM customer_order), @p6)`

	var id int
	err := tx.QueryRowContext(ctx, query, orderedOn, deliverOn, in.PickupPointID, userID, firstPickupCode-1, in.StatusID).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert order: %w", err)
	}
	return id, nil
}

func updateOrder(ctx context.Context, tx *sql.Tx, in OrderInput, orderedOn, deliverOn time.Time) error {
	const query = `
UPDATE customer_order
SET ordered_on = @p2, deliver_on = @p3, pickup_point_id = @p4, order_status_id = @p5
WHERE order_id = @p1`

	result, err := tx.ExecContext(ctx, query, in.ID, orderedOn, deliverOn, in.PickupPointID, in.StatusID)
	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return inputErrorf("Заказа № %d уже нет в базе. Обновите список.", in.ID)
	}
	return nil
}

// DeleteOrder removes the order together with its items.
func (s *Store) DeleteOrder(ctx context.Context, id int) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM customer_order WHERE order_id = @p1`, id); err != nil {
		return fmt.Errorf("delete order: %w", err)
	}
	return nil
}

func (s *Store) articles(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT article FROM product`)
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
