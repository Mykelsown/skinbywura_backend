package types

import "time"

// OrderStatuses lists every status an order can have, in the order it normally moves through them.
var OrderStatuses = []string{"pending", "confirmed", "shipped", "delivered", "cancelled"}

// AdminOrder is an order plus the customer it belongs to, for the owner dashboard.
type AdminOrder struct {
	Order
	CustomerName  string `json:"customer_name"`
	CustomerEmail string `json:"customer_email"`
}

// UpdateOrderStatusRequest moves an order to a new status.
type UpdateOrderStatusRequest struct {
	Status string `json:"status"`
}

// ContactMessage is a saved contact form submission.
type ContactMessage struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Topic     string    `json:"topic"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}
