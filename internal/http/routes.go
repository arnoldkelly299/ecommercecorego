package http

import (
	"net/http"

	"github.com/arnoldkelly299/ecommerce-backend/internal/store"
)

func RegisterRoutes(mux *http.ServeMux, handler *HTTPHandler, store *store.MemoryStore) {
	mux.HandleFunc("/products", handler.ListProducts(store.ListProducts()))
	mux.HandleFunc("/orders", handler.CreateOrder())
}
