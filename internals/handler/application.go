
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Davethompson01/keppa.git/config"
	"github.com/Davethompson01/keppa.git/internals/middleware"
	"github.com/Davethompson01/keppa.git/internals/service"
)

func Apply(api config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			JobID   int    `json:"job_id"`
			Message string `json:"message"`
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

		application, err := service.Apply(api, req.JobID, claims.UserID, req.Message)
		if err != nil {
			respondJSON(w, http.StatusBadRequest, false, err.Error(), nil)
			return
		}

		respondJSON(w, http.StatusCreated, true, "Application submitted successfully", application)
	}
}

func Accept(api config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ApplicationID int `json:"application_id"`
			JobID         int `json:"job_id"`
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

		message, err := service.Accept(api, req.ApplicationID, claims.UserID, req.JobID)
		if err != nil {
			respondJSON(w, http.StatusForbidden, false, err.Error(), nil)
			return
		}

		respondJSON(w, http.StatusOK, true, message, nil)
	}
}

func Reject(api config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ApplicationID int `json:"application_id"`
			JobID         int `json:"job_id"`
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

		message, err := service.Reject(api, req.ApplicationID, claims.UserID, req.JobID)
		if err != nil {
			respondJSON(w, http.StatusForbidden, false, err.Error(), nil)
			return
		}

		respondJSON(w, http.StatusOK, true, message, nil)
	}
}

func GetApplication(api config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			respondJSON(w, http.StatusBadRequest, false, "Invalid application ID", nil)
			return
		}

		application, err := service.Application(api, id)
		if err != nil {
			respondJSON(w, http.StatusNotFound, false, "Application not found", nil)
			return
		}

		respondJSON(w, http.StatusOK, true, "Application retrieved successfully", application)
	}
}

func CancelApplication(api config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			respondJSON(w, http.StatusBadRequest, false, "Invalid application ID", nil)
			return
		}

		claims, ok := r.Context().Value(middleware.ClaimsKey).(*service.Claims)
		if !ok || claims == nil {
			respondJSON(w, http.StatusUnauthorized, false, "Unauthorized", nil)
			return
		}

		err = service.CancelApplication(api, id, claims.UserID)
		if err != nil {
			respondJSON(w, http.StatusBadRequest, false, err.Error(), nil)
			return
		}

		respondJSON(w, http.StatusOK, true, "Application cancelled successfully", nil)
	}
}
