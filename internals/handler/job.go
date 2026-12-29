package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Davethompson01/keppa/config"
	"github.com/Davethompson01/keppa/internals/middleware"
	"github.com/Davethompson01/keppa/internals/models"
	"github.com/Davethompson01/keppa/internals/service"
)

func CreateJob(api config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var job models.Job

		if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
			respondJSON(w, http.StatusBadRequest, false, "Invalid request body", nil)
			return
		}

		claims, ok := r.Context().Value(middleware.ClaimsKey).(*service.Claims)
		if !ok || claims == nil {
			respondJSON(w, http.StatusUnauthorized, false, "Unauthorized", nil)
			return
		}

		// Always derive the owner from the authenticated user.
		job.UserID = claims.UserID

		createdJob, err := service.CreateJob(api, job)
		if err != nil {
			respondJSON(w, http.StatusBadRequest, false, err.Error(), nil)
			return
		}

		respondJSON(
			w,
			http.StatusCreated,
			true,
			"Job created successfully",
			createdJob,
		)
	}
}
