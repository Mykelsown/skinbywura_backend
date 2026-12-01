package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mykelsown/skinbywura_backend.git/internal/types"
)

// ErrPaymentNotFound is returned for a payment reference this shop never issued.
var ErrPaymentNotFound = errors.New("payment not found")

// PaymentAttempt links a Paystack reference to the order and the amount it must cover.
type PaymentAttempt struct {
	Reference  string
	OrderID    int64
	UserID     int64
	AmountKobo int64
}

// GetOrderForUser returns an order only if it belongs to the user.
func (s *Store) GetOrderForUser(ctx context.Context, userID, orderID int64) (types.Order, error) {
	var owner int64
	if err := s.Pool.QueryRow(ctx, `SELECT user_id FROM orders WHERE id = $1`, orderID).Scan(&owner); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return types.Order{}, ErrOrderNotFound
		}
		return types.Order{}, err
	}
	if owner != userID {
		return types.Order{}, ErrOrderNotFound
	}
	return s.getOrderByID(ctx, orderID)
}

// CreatePaymentAttempt records a reference before the customer is sent to Paystack.
func (s *Store) CreatePaymentAttempt(ctx context.Context, reference string, orderID, amountKobo int64) error {
	_, err := s.Pool.Exec(ctx, `
		INSERT INTO payment_attempts (reference, order_id, amount_kobo) VALUES ($1, $2, $3)
	`, reference, orderID, amountKobo)
	return err
}

// GetPaymentAttempt looks up a reference issued by this shop.
func (s *Store) GetPaymentAttempt(ctx context.Context, reference string) (PaymentAttempt, error) {
	a := PaymentAttempt{Reference: reference}
	err := s.Pool.QueryRow(ctx, `
		SELECT pa.order_id, o.user_id, pa.amount_kobo
		FROM payment_attempts pa
		JOIN orders o ON o.id = pa.order_id
		WHERE pa.reference = $1
	`, reference).Scan(&a.OrderID, &a.UserID, &a.AmountKobo)
	if errors.Is(err, pgx.ErrNoRows) {
		return PaymentAttempt{}, ErrPaymentNotFound
	}
	return a, err
}

// MarkOrderPaid records a verified payment. A pending order moves to confirmed.
// It reports false when the order was already paid, so callers send notifications exactly once
// even if the browser callback and the webhook arrive together.
func (s *Store) MarkOrderPaid(ctx context.Context, orderID int64, reference string) (bool, error) {
	tag, err := s.Pool.Exec(ctx, `
		UPDATE orders
		SET payment_status = 'paid',
		    paid_at = now(),
		    payment_reference = $2,
		    status = CASE WHEN status = 'pending' THEN 'confirmed' ELSE status END
		WHERE id = $1 AND payment_status = 'unpaid'
	`, orderID, reference)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
