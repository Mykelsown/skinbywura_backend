package paystack

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInitializeSendsKeyAndReturnsURL(t *testing.T) {
	var got InitRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transaction/initialize" || r.Header.Get("Authorization") != "Bearer sk_test_x" {
			t.Errorf("unexpected request %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"status":true,"message":"ok","data":{"authorization_url":"https://checkout.paystack.com/abc","reference":"R1"}}`))
	}))
	defer srv.Close()

	u, err := New("sk_test_x", srv.URL).Initialize(context.Background(), InitRequest{Email: "a@b.co", Amount: 650000, Currency: "NGN", Reference: "R1"})
	if err != nil {
		t.Fatal(err)
	}
	if u != "https://checkout.paystack.com/abc" || got.Amount != 650000 || got.Reference != "R1" {
		t.Fatalf("url=%s body=%+v", u, got)
	}
}

func TestVerifyParsesTransactionAndSurfacesErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/transaction/verify/missing" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"status":false,"message":"Transaction reference not found"}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":true,"message":"ok","data":{"status":"success","reference":"R1","amount":650000,"currency":"NGN"}}`))
	}))
	defer srv.Close()
	c := New("sk_test_x", srv.URL)

	tx, err := c.Verify(context.Background(), "R1")
	if err != nil || tx.Status != "success" || tx.Amount != 650000 || tx.Currency != "NGN" {
		t.Fatalf("tx=%+v err=%v", tx, err)
	}
	if _, err := c.Verify(context.Background(), "missing"); err == nil {
		t.Fatal("expected an error for an unknown reference")
	}
}

func TestValidSignature(t *testing.T) {
	body := []byte(`{"event":"charge.success"}`)
	mac := hmac.New(sha512.New, []byte("sk_test_x"))
	mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))

	if !ValidSignature("sk_test_x", body, sig) {
		t.Fatal("valid signature rejected")
	}
	if ValidSignature("sk_test_other", body, sig) || ValidSignature("sk_test_x", []byte(`{}`), sig) || ValidSignature("sk_test_x", body, "") {
		t.Fatal("invalid signature accepted")
	}
}
