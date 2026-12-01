package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mykelsown/skinbywura_backend.git/internal/types"
)

// ErrOrderNotFound is returned when an order id does not exist.
var ErrOrderNotFound = errors.New("order not found")

// adminOrderSelect is the shared SELECT list for an order row joined to its customer.
const adminOrderSelect = `
	SELECT o.id, o.status, o.total, o.created_at, o.ship_name, o.ship_phone, o.ship_address,
	       o.ship_city, o.ship_state, o.notes, o.payment_status, o.paid_at, u.name, u.email
	FROM orders o
	JOIN users u ON u.id = o.user_id
`

func scanAdminOrder(row pgx.Row) (types.AdminOrder, error) {
	var o types.AdminOrder
	err := row.Scan(&o.ID, &o.Status, &o.Total, &o.CreatedAt, &o.ShipName, &o.ShipPhone, &o.ShipAddress,
		&o.ShipCity, &o.ShipState, &o.Notes, &o.PaymentStatus, &o.PaidAt, &o.CustomerName, &o.CustomerEmail)
	return o, err
}

// ListAllOrders returns the newest orders across every customer, optionally filtered by status.
func (s *Store) ListAllOrders(ctx context.Context, status string, limit int) ([]types.AdminOrder, error) {
	rows, err := s.Pool.Query(ctx, adminOrderSelect+`
		WHERE ($1 = '' OR o.status = $1)
		ORDER BY o.created_at DESC, o.id DESC
		LIMIT $2
	`, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]types.AdminOrder, 0)
	ids := make([]int64, 0)
	for rows.Next() {
		o, err := scanAdminOrder(rows)
		if err != nil {
			return nil, err
		}
		o.Items = []types.OrderItem{}
		orders = append(orders, o)
		ids = append(ids, o.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	if len(ids) == 0 {
		return orders, nil
	}

	// One query for every item instead of one per order.
	itemRows, err := s.Pool.Query(ctx, `
		SELECT order_id, id, product_id, product_name, product_price, qty
		FROM order_items
		WHERE order_id = ANY($1)
		ORDER BY id ASC
	`, ids)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	index := make(map[int64]int, len(orders))
	for i, o := range orders {
		index[o.ID] = i
	}
	for itemRows.Next() {
		var orderID int64
		var it types.OrderItem
		if err := itemRows.Scan(&orderID, &it.ID, &it.ProductID, &it.Name, &it.Price, &it.Qty); err != nil {
			return nil, err
		}
		if i, ok := index[orderID]; ok {
			orders[i].Items = append(orders[i].Items, it)
		}
	}
	return orders, itemRows.Err()
}

// GetAdminOrder returns one order with its customer and items.
func (s *Store) GetAdminOrder(ctx context.Context, id int64) (types.AdminOrder, error) {
	o, err := scanAdminOrder(s.Pool.QueryRow(ctx, adminOrderSelect+`WHERE o.id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return types.AdminOrder{}, ErrOrderNotFound
		}
		return types.AdminOrder{}, err
	}
	items, err := s.getOrderItemsByOrderID(ctx, id)
	if err != nil {
		return types.AdminOrder{}, err
	}
	o.Items = items
	return o, nil
}

// SetOrderStatus changes an order's status and reports the status it had before.
func (s *Store) SetOrderStatus(ctx context.Context, id int64, status string) (previous string, err error) {
	err = s.Pool.QueryRow(ctx, `
		UPDATE orders o SET status = $2
		FROM (SELECT id, status FROM orders WHERE id = $1 FOR UPDATE) old
		WHERE o.id = old.id
		RETURNING old.status
	`, id, status).Scan(&previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrOrderNotFound
	}
	return previous, err
}

// ListContactMessages returns the newest contact form messages.
func (s *Store) ListContactMessages(ctx context.Context, limit int) ([]types.ContactMessage, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id, name, email, topic, message, created_at
		FROM contact_messages
		ORDER BY created_at DESC, id DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	msgs := make([]types.ContactMessage, 0)
	for rows.Next() {
		var m types.ContactMessage
		if err := rows.Scan(&m.ID, &m.Name, &m.Email, &m.Topic, &m.Message, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

// SetAdmin grants or removes owner access for the account with this email.
func (s *Store) SetAdmin(ctx context.Context, email string, admin bool) error {
	tag, err := s.Pool.Exec(ctx, `UPDATE users SET is_admin = $2 WHERE email = $1`, email, admin)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
