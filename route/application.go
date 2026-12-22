package route

import (
	"github.com/Davethompson01/keppa.git/config"
	"github.com/Davethompson01/keppa.git/internals/handler"
	"github.com/go-chi/chi/v5"
)

func Application(api config.ApiConfig, r chi.Router) {
	r.Route("/application", func(r chi.Router) {
		r.Post("/apply", handler.Apply(api))
		r.Post("/accept", handler.Accept(api))
		r.Post("/reject", handler.Reject(api))
		r.Get("/{id}", handler.GetApplication(api))
		r.Delete("/{id}", handler.CancelApplication(api))
	})
}
