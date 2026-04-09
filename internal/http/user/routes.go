package user

import "github.com/go-chi/chi/v5"

func RegisterUsersRoutes(r chi.Router, h *Handler) {
	r.Route("/users", func(r chi.Router) {

		r.Get("/", h.GetUsers)
		r.Get("/{id}", h.GetUserByID)
		r.Post("/", h.CreateUser)
		r.Put("/{id}", h.UpdateUser)
		r.Delete("/{id}", h.DeleteUser)
	})
}
