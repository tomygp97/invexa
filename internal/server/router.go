package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/tomygp97/invexa/internal/http/product"
)

type HTTPHandler struct {
	Product *product.Handler
}

func NewRouter(h *HTTPHandler) http.Handler {
	r := chi.NewRouter()

	// registramos rutas por modulo
	product.RegisterProductsRoutes(r, h.Product)

	return r
}
