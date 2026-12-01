package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"github.com/Mykelsown/skinbywura_backend.git/internal/mailer"
	"github.com/Mykelsown/skinbywura_backend.git/internal/paystack"
	"github.com/Mykelsown/skinbywura_backend.git/internal/store"
	"github.com/Mykelsown/skinbywura_backend.git/internal/types"
)

var (
	ErrPaymentsDisabled   = errors.New("online payment is not available")
	ErrNotPayable         = errors.New("this order cannot be paid online")
	ErrPaymentNotFound    = store.ErrPaymentNotFound
	ErrPaymentNotComplete = errors.New("payment was not completed")
)

// PaymentGateway is the part of Paystack the service uses, so tests can swap it out.
type PaymentGateway interface {
	Initialize(ctx context.Context, in paystack.InitRequest) (string, error)
	Verify(ctx context.Context, reference string) (paystack.Transaction, error)
}

// PaymentsEnabled reports whether online card payment is switched on (PAYSTACK_SECRET_KEY set).
func (s *Service) PaymentsEnabled() bool { return s.opts.Payments != nil }

// StartPayment creates a Paystack transaction for one of the user's pending, unpaid orders
// and returns the checkout URL to redirect the customer to.
func (s *Service) StartPayment(ctx context.Context, user types.User, orderID int64) (string, error) {
	if !s.PaymentsEnabled() {
		return "", ErrPaymentsDisabled
	}
	order, err := s.store.GetOrderForUser(ctx, user.ID, orderID)
	if err != nil {
		return "", err
	}
	if !payable(order) {
		return "", ErrNotPayable
	}

	suffix, err := randomToken()
	if err != nil {
		return "", err
	}
	reference := fmt.Sprintf("SBW-%d-%s", order.ID, suffix[:12])
	amount := int64(order.Total) * 100 // naira to kobo

	if err := s.store.CreatePaymentAttempt(ctx, reference, order.ID, amount); err != nil {
		return "", err
	}
	return s.opts.Payments.Initialize(ctx, paystack.InitRequest{
		Email:       user.Email,
		Amount:      amount,
		Currency:    "NGN",
		Reference:   reference,
		CallbackURL: s.opts.FrontendURL + "/payment/callback",
		Metadata:    map[string]any{"order_id": order.ID},
	})
}

// VerifyPaymentForUser confirms a payment the signed-in user just made (the browser callback).
func (s *Service) VerifyPaymentForUser(ctx context.Context, user types.User, reference string) (types.Order, error) {
	attempt, err := s.store.GetPaymentAttempt(ctx, strings.TrimSpace(reference))
	if err != nil {
		return types.Order{}, err
	}
	if attempt.UserID != user.ID {
		return types.Order{}, ErrPaymentNotFound
	}
	if err := s.confirmPayment(ctx, attempt); err != nil {
		return types.Order{}, err
	}
	return s.store.GetOrderForUser(ctx, user.ID, attempt.OrderID)
}

// HandleWebhookCharge confirms a payment reported by Paystack's webhook. The signature was already
// checked; the transaction is still re-verified so the amount comes from Paystack's API, not the payload.
func (s *Service) HandleWebhookCharge(ctx context.Context, reference string) error {
	attempt, err := s.store.GetPaymentAttempt(ctx, reference)
	if err != nil {
		return err
	}
	return s.confirmPayment(ctx, attempt)
}

func (s *Service) confirmPayment(ctx context.Context, attempt store.PaymentAttempt) error {
	if !s.PaymentsEnabled() {
		return ErrPaymentsDisabled
	}
	tx, err := s.opts.Payments.Verify(ctx, attempt.Reference)
	if err != nil {
		return err
	}
	if !paymentCovers(tx, attempt) {
		if tx.Status == "success" {
			// Paid, but not the amount we asked for: never mark it paid automatically.
			slog.Error("payment amount mismatch", "reference", attempt.Reference, "want_kobo", attempt.AmountKobo, "got_kobo", tx.Amount, "currency", tx.Currency)
		}
		return ErrPaymentNotComplete
	}

	changed, err := s.store.MarkOrderPaid(ctx, attempt.OrderID, attempt.Reference)
	if err != nil {
		return err
	}
	if changed {
		s.notifyPaid(ctx, attempt.OrderID)
	}
	return nil
}

func (s *Service) notifyPaid(ctx context.Context, orderID int64) {
	o, err := s.store.GetAdminOrder(ctx, orderID)
	if err != nil {
		slog.Error("load paid order for email", "order", orderID, "err", err)
		return
	}
	s.sendAsync(mailer.Message{
		To:      o.CustomerEmail,
		Subject: fmt.Sprintf("%s order #%d: payment received", s.opts.StoreName, o.ID),
		Text: fmt.Sprintf("Hi %s,\n\nWe have received your card payment of %s. Your order is confirmed and we are preparing it.\n\n%s%s\n%s",
			o.CustomerName, formatNaira(o.Total), orderSummary(o.Order), deliveryBlock(o.Order), s.opts.StoreName),
		ReplyTo: s.opts.StoreEmail,
	})
	if s.opts.StoreEmail != "" {
		note := ""
		if o.Status == "cancelled" {
			note = "\nNOTE: this order was already cancelled. Refund the customer from the Paystack dashboard.\n"
		}
		s.sendAsync(mailer.Message{
			To:      s.opts.StoreEmail,
			Subject: fmt.Sprintf("Order #%d paid online (%s)", o.ID, formatNaira(o.Total)),
			Text:    fmt.Sprintf("Order #%d from %s <%s> was paid by card through Paystack.\n%s\n%s%s", o.ID, o.CustomerName, o.CustomerEmail, note, orderSummary(o.Order), deliveryBlock(o.Order)),
			ReplyTo: o.CustomerEmail,
		})
	}
}

// payable is true for orders a customer may still pay online.
func payable(o types.Order) bool {
	return o.Status == "pending" && o.PaymentStatus != "paid" && o.Total > 0
}

// paymentCovers checks Paystack's verified transaction against what this shop asked for.
func paymentCovers(tx paystack.Transaction, a store.PaymentAttempt) bool {
	return tx.Status == "success" && tx.Reference == a.Reference && tx.Currency == "NGN" && tx.Amount == a.AmountKobo
}

// payLink is the profile page, where unpaid orders have a Pay now button.
func (s *Service) payLink() string {
	u, err := url.JoinPath(s.opts.FrontendURL, "profile")
	if err != nil {
		return s.opts.FrontendURL + "/profile"
	}
	return u
}
