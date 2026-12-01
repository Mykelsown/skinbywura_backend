package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Mykelsown/skinbywura_backend.git/internal/service"
	"github.com/Mykelsown/skinbywura_backend.git/internal/types"
)

// AdminHandler serves the owner dashboard. Every route is behind RequireAdmin.
type AdminHandler struct {
	service *service.Service
}

// NewAdminHandler creates an admin handler from a service dependency.
func NewAdminHandler(s *service.Service) *AdminHandler {
	return &AdminHandler{service: s}
}

// ListOrders returns recent orders, optionally filtered with ?status=.
func (h *AdminHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.service.ListAdminOrders(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		if errors.Is(err, service.ErrInvalidStatus) {
			WriteErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		serverError(w, r, "failed to load orders", err)
		return
	}
	WriteJSON(w, http.StatusOK, orders)
}

// UpdateOrder changes the status of one order.
func (h *AdminHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		WriteErrorJSON(w, http.StatusBadRequest, "invalid order id")
		return
	}
	var req types.UpdateOrderStatusRequest
	if err := decodeJSON(w, r, &req); err != nil {
		WriteErrorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	order, err := h.service.UpdateOrderStatus(r.Context(), id, req.Status)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidStatus):
			WriteErrorJSON(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrOrderNotFound):
			WriteErrorJSON(w, http.StatusNotFound, err.Error())
		default:
			serverError(w, r, "failed to update order", err)
		}
		return
	}
	WriteJSON(w, http.StatusOK, order)
}

// ListMessages returns recent contact form messages.
func (h *AdminHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	msgs, err := h.service.ListContactMessages(r.Context())
	if err != nil {
		serverError(w, r, "failed to load messages", err)
		return
	}
	WriteJSON(w, http.StatusOK, msgs)
}
