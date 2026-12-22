package route

import (
	"github.com/Davethompson01/keppa.git/config"
	"github.com/Davethompson01/keppa.git/internals/handler"
	"github.com/go-chi/chi/v5"
)

func Job(api config.ApiConfig, r chi.Router) {
	r.Route("/job", func(r chi.Router) {
		r.Post("/", handler.CreateJob(api))
		r.Delete("/cancel", handler.CancelJob(api))
		r.Patch("/{id}/complete", handler.UpdateJobStatusCompleted(api))
	})
}
