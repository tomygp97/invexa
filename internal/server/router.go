package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/tomygp97/invexa/internal/http/product"
	"github.com/tomygp97/invexa/internal/http/user"
)

type HTTPHandler struct {
	Product *product.Handler
	User    *user.Handler
}

func NewRouter(h *HTTPHandler) http.Handler {
	r := chi.NewRouter()

	// registramos rutas por modulo
	product.RegisterProductsRoutes(r, h.Product)
	user.RegisterUsersRoutes(r, h.User)

	return r
}
