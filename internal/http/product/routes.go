package product

import (
	"github.com/go-chi/chi/v5"
)

func RegisterProductsRoutes(r chi.Router, h *Handler) {
	r.Route("/products", func(r chi.Router) {

		r.Get("/", h.GetProducts)
		r.Get("/{id}", h.GetProductByID)
		r.Post("/", h.CreateProduct)
		r.Put("/{id}", h.UpdateProduct)
		r.Delete("/{id}", h.DeleteProduct)
	})
}
