package route

import (
	"github.com/Davethompson01/keppa/config"
	"github.com/Davethompson01/keppa/internals/handler"
	"github.com/Davethompson01/keppa/internals/middleware"
	"github.com/go-chi/chi/v5"
)

// Register mounts every endpoint. Only login is public.
func Register(api config.ApiConfig, r chi.Router) {
	r.Post("/auth/pi", handler.PiAuthHandler(api))

	r.Group(func(r chi.Router) {
		r.Use(middleware.JWTMiddleware)
		Application(api, r)
		Job(api, r)

		r.Route("/escrows/{id}", func(r chi.Router) {
			r.Get("/", handler.GetEscrow(api))
			r.Post("/submit", handler.SubmitWork(api))
			r.Post("/approve", handler.ApproveWork(api))
			r.Post("/cancel", handler.CancelEscrow(api))
			r.Post("/dispute", handler.OpenDispute(api))
		})

		r.Post("/payments/approve", handler.ApprovePayment(api))
		r.Post("/payments/complete", handler.CompletePayment(api))
		r.Post("/payments/incomplete", handler.IncompletePayment(api))

		r.Route("/admin/escrows/{id}", func(r chi.Router) {
			r.Use(middleware.Admin(api.DB))
			r.Post("/resolve", handler.ResolveDispute(api))
			r.Post("/settle", handler.SettlePayout(api))
		})
	})
}
