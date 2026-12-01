package service

import (
	"testing"

	"github.com/Mykelsown/skinbywura_backend.git/internal/paystack"
	"github.com/Mykelsown/skinbywura_backend.git/internal/store"
	"github.com/Mykelsown/skinbywura_backend.git/internal/types"
)

func TestPaymentCovers(t *testing.T) {
	a := store.PaymentAttempt{Reference: "SBW-1-abc", AmountKobo: 650000}
	ok := paystack.Transaction{Status: "success", Reference: "SBW-1-abc", Amount: 650000, Currency: "NGN"}
	if !paymentCovers(ok, a) {
		t.Fatal("exact successful payment rejected")
	}
	bad := map[string]paystack.Transaction{
		"failed":         {Status: "failed", Reference: "SBW-1-abc", Amount: 650000, Currency: "NGN"},
		"short amount":   {Status: "success", Reference: "SBW-1-abc", Amount: 100, Currency: "NGN"},
		"wrong currency": {Status: "success", Reference: "SBW-1-abc", Amount: 650000, Currency: "USD"},
		"other ref":      {Status: "success", Reference: "SBW-2-xyz", Amount: 650000, Currency: "NGN"},
	}
	for name, tx := range bad {
		if paymentCovers(tx, a) {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestPayable(t *testing.T) {
	cases := []struct {
		o    types.Order
		want bool
	}{
		{types.Order{Status: "pending", PaymentStatus: "unpaid", Total: 5000}, true},
		{types.Order{Status: "pending", PaymentStatus: "paid", Total: 5000}, false},
		{types.Order{Status: "confirmed", PaymentStatus: "unpaid", Total: 5000}, false},
		{types.Order{Status: "cancelled", PaymentStatus: "unpaid", Total: 5000}, false},
		{types.Order{Status: "pending", PaymentStatus: "unpaid", Total: 0}, false},
	}
	for _, c := range cases {
		if got := payable(c.o); got != c.want {
			t.Errorf("payable(%+v)=%v want %v", c.o, got, c.want)
		}
	}
}

func TestPaymentsDisabledWithoutGateway(t *testing.T) {
	if New(nil, Options{}).PaymentsEnabled() {
		t.Fatal("payments must be off without a Paystack key")
	}
}
