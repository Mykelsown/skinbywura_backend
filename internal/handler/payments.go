package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Mykelsown/skinbywura_backend.git/internal/paystack"
	"github.com/Mykelsown/skinbywura_backend.git/internal/service"
	"github.com/Mykelsown/skinbywura_backend.git/internal/types"
)

// PaymentHandler serves online card payment (Paystack) and the public store config.
type PaymentHandler struct {
	service   *service.Service
	secretKey string // used only to check webhook signatures
}

// NewPaymentHandler creates a payment handler. secretKey is PAYSTACK_SECRET_KEY (may be empty).
func NewPaymentHandler(s *service.Service, secretKey string) *PaymentHandler {
	return &PaymentHandler{service: s, secretKey: secretKey}
}

// Config tells the storefront which optional features are switched on.
func (h *PaymentHandler) Config(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, http.StatusOK, map[string]bool{"online_payment": h.service.PaymentsEnabled()})
}

// Start creates a Paystack checkout for one of the user's orders and returns its URL.
func (h *PaymentHandler) Start(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(types.UserContextKey).(types.User)
	if !ok {
		WriteErrorJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		WriteErrorJSON(w, http.StatusBadRequest, "invalid order id")
		return
	}

	authURL, err := h.service.StartPayment(r.Context(), user, id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrPaymentsDisabled):
			WriteErrorJSON(w, http.StatusNotFound, err.Error())
		case errors.Is(err, service.ErrOrderNotFound):
			WriteErrorJSON(w, http.StatusNotFound, err.Error())
		case errors.Is(err, service.ErrNotPayable):
			WriteErrorJSON(w, http.StatusConflict, err.Error())
		default:
			serverError(w, r, "could not start payment, please try again", err)
		}
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"authorization_url": authURL})
}

// Verify is called by the storefront when Paystack redirects the customer back.
func (h *PaymentHandler) Verify(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(types.UserContextKey).(types.User)
	if !ok {
		WriteErrorJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	ref := r.URL.Query().Get("reference")
	if ref == "" {
		WriteErrorJSON(w, http.StatusBadRequest, "reference is required")
		return
	}

	order, err := h.service.VerifyPaymentForUser(r.Context(), user, ref)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrPaymentNotFound), errors.Is(err, service.ErrPaymentsDisabled):
			WriteErrorJSON(w, http.StatusNotFound, "payment not found")
		case errors.Is(err, service.ErrPaymentNotComplete):
			WriteErrorJSON(w, http.StatusPaymentRequired, err.Error())
		default:
			serverError(w, r, "could not check payment, please refresh in a moment", err)
		}
		return
	}
	WriteJSON(w, http.StatusOK, order)
}

// Webhook receives Paystack events. It answers 200 for anything it does not act on, so Paystack
// stops retrying, and 500 only when a real payment could not be recorded, so Paystack retries it.
func (h *PaymentHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes))
	if err != nil {
		WriteErrorJSON(w, http.StatusBadRequest, "invalid body")
		return
	}
	if !paystack.ValidSignature(h.secretKey, body, r.Header.Get("x-paystack-signature")) {
		WriteErrorJSON(w, http.StatusUnauthorized, "invalid signature")
		return
	}

	var event struct {
		Event string `json:"event"`
		Data  struct {
			Reference string `json:"reference"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &event); err != nil || event.Event != "charge.success" || event.Data.Reference == "" {
		w.WriteHeader(http.StatusOK)
		return
	}

	err = h.service.HandleWebhookCharge(r.Context(), event.Data.Reference)
	switch {
	case err == nil:
	case errors.Is(err, service.ErrPaymentNotFound):
		slog.Warn("webhook for unknown payment reference", "reference", event.Data.Reference)
	case errors.Is(err, service.ErrPaymentNotComplete):
		slog.Warn("webhook charge did not verify", "reference", event.Data.Reference)
	default:
		serverError(w, r, "failed to record payment", err)
		return
	}
	w.WriteHeader(http.StatusOK)
}
