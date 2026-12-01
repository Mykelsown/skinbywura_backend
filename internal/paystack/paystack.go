// Package paystack is a minimal client for the Paystack transactions API using only the standard library:
// initialize a payment, verify it, and check webhook signatures.
package paystack

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultBaseURL is the live Paystack API. Test and live mode are chosen by the secret key, not the URL.
const DefaultBaseURL = "https://api.paystack.co"

// Client talks to Paystack with a secret key.
type Client struct {
	SecretKey string
	BaseURL   string
	HTTP      *http.Client
}

// New builds a client. An empty baseURL means the real Paystack API.
func New(secretKey, baseURL string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return &Client{
		SecretKey: secretKey,
		BaseURL:   strings.TrimRight(baseURL, "/"),
		HTTP:      &http.Client{Timeout: 15 * time.Second},
	}
}

// InitRequest starts a payment. Amount is in kobo (naira x 100).
type InitRequest struct {
	Email       string         `json:"email"`
	Amount      int64          `json:"amount"`
	Currency    string         `json:"currency"`
	Reference   string         `json:"reference"`
	CallbackURL string         `json:"callback_url"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// Transaction is the part of a verified transaction the shop relies on.
type Transaction struct {
	Status    string `json:"status"` // "success", "failed", "abandoned", ...
	Reference string `json:"reference"`
	Amount    int64  `json:"amount"` // kobo
	Currency  string `json:"currency"`
}

type envelope struct {
	Status  bool            `json:"status"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// Initialize creates the transaction and returns the checkout page URL to send the customer to.
func (c *Client) Initialize(ctx context.Context, in InitRequest) (string, error) {
	body, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	var data struct {
		AuthorizationURL string `json:"authorization_url"`
	}
	if err := c.do(ctx, http.MethodPost, "/transaction/initialize", body, &data); err != nil {
		return "", err
	}
	if data.AuthorizationURL == "" {
		return "", errors.New("paystack: no authorization_url in response")
	}
	return data.AuthorizationURL, nil
}

// Verify asks Paystack for the final state of a transaction. Never trust the browser redirect alone.
func (c *Client) Verify(ctx context.Context, reference string) (Transaction, error) {
	var tx Transaction
	err := c.do(ctx, http.MethodGet, "/transaction/verify/"+url.PathEscape(reference), nil, &tx)
	return tx, err
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, out any) error {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.SecretKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("paystack %s %s: status %d, unreadable response", method, path, resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 || !env.Status {
		return fmt.Errorf("paystack %s %s: status %d: %s", method, path, resp.StatusCode, env.Message)
	}
	return json.Unmarshal(env.Data, out)
}

// ValidSignature reports whether a webhook body was signed with this secret key
// (header x-paystack-signature = hex HMAC-SHA512 of the raw body).
func ValidSignature(secretKey string, body []byte, signature string) bool {
	if secretKey == "" || signature == "" {
		return false
	}
	mac := hmac.New(sha512.New, []byte(secretKey))
	mac.Write(body)
	want := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(strings.ToLower(strings.TrimSpace(signature))))
}
