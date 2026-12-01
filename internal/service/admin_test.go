package service

import (
	"strings"
	"testing"

	"github.com/Mykelsown/skinbywura_backend.git/internal/types"
)

func TestStatusEmail(t *testing.T) {
	o := types.AdminOrder{CustomerName: "Ada", Order: types.Order{ID: 7, Status: "shipped", Total: 5000,
		Items: []types.OrderItem{{Name: "Toner", Price: 5000, Qty: 1}}}}
	got := statusEmail("Shop", o)
	if !strings.Contains(got, "on its way") || !strings.Contains(got, "Order #7") || !strings.Contains(got, "Toner") {
		t.Fatalf("unexpected email: %s", got)
	}
	o.Status = "pending"
	if statusEmail("Shop", o) != "" {
		t.Fatal("moving back to pending must not email the customer")
	}
}

func TestStatusLabelCoversEveryStatus(t *testing.T) {
	for _, s := range types.OrderStatuses {
		if statusLabel(s) == "" {
			t.Fatalf("no label for %q", s)
		}
	}
}
