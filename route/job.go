package route

import (
	"github.com/Davethompson01/keppa/config"
	"github.com/Davethompson01/keppa/internals/handler"
	"github.com/go-chi/chi/v5"
)

func Job(api config.ApiConfig, r chi.Router) {
	r.Post("/job", handler.CreateJob(api))
}
