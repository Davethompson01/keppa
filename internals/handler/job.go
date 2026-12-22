package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Davethompson01/keppa.git/config"
	"github.com/Davethompson01/keppa.git/internals/middleware"
	"github.com/Davethompson01/keppa.git/internals/models"
	"github.com/Davethompson01/keppa.git/internals/service"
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

func CancelJob(api config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			JobID int `json:"job_id"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondJSON(w, http.StatusBadRequest, false, "Invalid request body", nil)
			return
		}

		claims, ok := r.Context().Value(middleware.ClaimsKey).(*service.Claims)
		if !ok || claims == nil {
			respondJSON(w, http.StatusUnauthorized, false, "Unauthorized", nil)
			return
		}

		message, err := service.CancelJob(api, req.JobID, claims.UserID)
		if err != nil {
			respondJSON(w, http.StatusBadRequest, false, err.Error(), nil)
			return
		}

		respondJSON(
			w,
			http.StatusOK,
			true,
			message,
			nil,
		)
	}
}

func UpdateJobStatusCompleted(api config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		jobID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || jobID <= 0 {
			respondJSON(w, http.StatusBadRequest, false, "Invalid job ID", nil)
			return
		}

		claims, ok := r.Context().Value(middleware.ClaimsKey).(*service.Claims)
		if !ok || claims == nil {
			respondJSON(w, http.StatusUnauthorized, false, "Unauthorized", nil)
			return
		}

		err = service.UpdateJobStatusCompleted(api, jobID, claims.UserID)
		if err != nil {
			respondJSON(w, http.StatusBadRequest, false, err.Error(), nil)
			return
		}

		respondJSON(
			w,
			http.StatusOK,
			true,
			"Job marked as completed successfully",
			nil,
		)
	}
}
