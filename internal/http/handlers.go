package http

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/arnoldkelly299/ecommerce-backend/internal/domain"
	"github.com/arnoldkelly299/ecommerce-backend/internal/service"
)

type HTTPHandler struct {
	orderService *service.OrderService
}

func NewHTTPHandler(orderService *service.OrderService) *HTTPHandler {
	return &HTTPHandler{orderService: orderService}
}

// List products endpoint
func (h *HTTPHandler) ListProducts(storeProducts []domain.Product) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(storeProducts)
	}
}

// Create order endpoint
func (h *HTTPHandler) CreateOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		var req struct {
			Items []domain.OrderItem `json:"items"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		order, err := h.orderService.CreateOrder(ctx, req.Items)
		if err != nil {
			switch err {
			case service.ErrEmptyOrder:
				http.Error(w, err.Error(), http.StatusBadRequest)
			default:
				http.Error(w, err.Error(), http.StatusConflict)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(order)
	}
}
