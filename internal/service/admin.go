package service

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/Mykelsown/skinbywura_backend.git/internal/mailer"
	"github.com/Mykelsown/skinbywura_backend.git/internal/store"
	"github.com/Mykelsown/skinbywura_backend.git/internal/types"
)

var (
	ErrOrderNotFound = store.ErrOrderNotFound
	ErrInvalidStatus = errors.New("status must be pending, confirmed, shipped, delivered or cancelled")
)

const adminListLimit = 200

// ListAdminOrders returns the newest orders for the owner dashboard. An empty status means all.
func (s *Service) ListAdminOrders(ctx context.Context, status string) ([]types.AdminOrder, error) {
	if status != "" && !slices.Contains(types.OrderStatuses, status) {
		return nil, ErrInvalidStatus
	}
	return s.store.ListAllOrders(ctx, status, adminListLimit)
}

// UpdateOrderStatus moves an order to a new status and emails the customer when it changes.
func (s *Service) UpdateOrderStatus(ctx context.Context, id int64, status string) (types.AdminOrder, error) {
	if !slices.Contains(types.OrderStatuses, status) {
		return types.AdminOrder{}, ErrInvalidStatus
	}
	previous, err := s.store.SetOrderStatus(ctx, id, status)
	if err != nil {
		return types.AdminOrder{}, err
	}
	order, err := s.store.GetAdminOrder(ctx, id)
	if err != nil {
		return types.AdminOrder{}, err
	}
	if previous != status {
		if text := statusEmail(s.opts.StoreName, order); text != "" {
			s.sendAsync(mailer.Message{
				To:      order.CustomerEmail,
				Subject: fmt.Sprintf("%s order #%d: %s", s.opts.StoreName, order.ID, statusLabel(status)),
				Text:    text,
				ReplyTo: s.opts.StoreEmail,
			})
		}
	}
	return order, nil
}

// ListContactMessages returns the newest contact form messages.
func (s *Service) ListContactMessages(ctx context.Context) ([]types.ContactMessage, error) {
	return s.store.ListContactMessages(ctx, adminListLimit)
}

func statusLabel(status string) string {
	switch status {
	case "pending":
		return "awaiting confirmation"
	case "confirmed":
		return "confirmed"
	case "shipped":
		return "on its way"
	case "delivered":
		return "delivered"
	case "cancelled":
		return "cancelled"
	}
	return status
}

// statusEmail is the customer-facing note for a status change. Moving back to pending sends nothing.
func statusEmail(storeName string, o types.AdminOrder) string {
	var line string
	switch o.Status {
	case "confirmed":
		line = "Your payment is confirmed and we are preparing your order."
	case "shipped":
		line = "Your order is on its way to you."
	case "delivered":
		line = "Your order has been marked as delivered. We hope you love it."
	case "cancelled":
		line = "Your order has been cancelled. If you did not expect this, reply to this email."
	default:
		return ""
	}
	return fmt.Sprintf("Hi %s,\n\n%s\n\nOrder #%d\n%s%s\n%s", o.CustomerName, line, o.ID, orderSummary(o.Order), deliveryBlock(o.Order), storeName)
}
