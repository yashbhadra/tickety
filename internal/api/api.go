package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/yashbhadra/tickety/internal/api"
)

func (hs *HTTPServer) NewRouter() chi.Router {
	r := chi.NewRouter()
	registerRoutes(r)
	return r
}

func registerRoutes(r chi.Router) {
	// Add middleware, routes, etc.
	r.Get("/health", api.Health)
	r.Route("/users", func(r chi.Router) {
		//r.Use(mw.Auth)
		r.Get("/", api.getUsers)
	})
}
