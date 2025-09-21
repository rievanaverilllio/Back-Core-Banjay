package main

import (
	"github.com/go-chi/chi/v5"
	userbiz "back-core-banjay/business/user"
)

func mapRoutes(r *chi.Mux) {
	uh := userbiz.NewHandler()
	r.Get("/api/v1/me", uh.GetMe)
}
