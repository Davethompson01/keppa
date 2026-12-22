package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Davethompson01/keppa.git/internals/service"
)

func (h *Handler) Apply(w http.ResponseWriter, r *http.Request) {
	var req struct {
		JobID   int    `json:"job_id"`
		Message string `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, response{
			Message: "Invalid request body",
		})
		return
	}

	userID, ok := getUserID(r)
	if !ok {
		respondJSON(w, http.StatusUnauthorized, response{
			Message: "Unauthenticated",
		})
		return
	}

	application, err := service.Apply(h.Api, req.JobID, userID, req.Message)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, response{
			Message: err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusCreated, response{
		Message: "Application submitted successfully",
		Data:    application,
	})
}

func (h *Handler) Accept(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ApplicationID int `json:"application_id"`
		JobID         int `json:"job_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, response{
			Message: "Invalid request body",
		})
		return
	}

	jobOwner, ok := getUserID(r)
	if !ok {
		respondJSON(w, http.StatusUnauthorized, response{
			Message: "Unauthenticated",
		})
		return
	}

	message, err := service.Accept(h.Api, req.ApplicationID, jobOwner, req.JobID)
	if err != nil {
		respondJSON(w, http.StatusForbidden, response{
			Message: err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, response{
		Message: message,
	})
}

func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ApplicationID int `json:"application_id"`
		JobID         int `json:"job_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, response{
			Message: "Invalid request body",
		})
		return
	}

	jobOwner, ok := getUserID(r)
	if !ok {
		respondJSON(w, http.StatusUnauthorized, response{
			Message: "Unauthenticated",
		})
		return
	}

	message, err := service.Reject(h.Api, req.ApplicationID, jobOwner, req.JobID)
	if err != nil {
		respondJSON(w, http.StatusForbidden, response{
			Message: err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, response{
		Message: message,
	})
}

func (h *Handler) GetApplication(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		respondJSON(w, http.StatusBadRequest, response{
			Message: "Invalid application ID",
		})
		return
	}

	application, err := service.Application(h.Api, id)
	if err != nil {
		respondJSON(w, http.StatusNotFound, response{
			Message: "Application not found",
		})
		return
	}

	respondJSON(w, http.StatusOK, response{
		Message: "Application retrieved successfully",
		Data:    application,
	})
}

func (h *Handler) CancelApplication(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		respondJSON(w, http.StatusBadRequest, response{
			Message: "Invalid application ID",
		})
		return
	}

	userID, ok := getUserID(r)
	if !ok {
		respondJSON(w, http.StatusUnauthorized, response{
			Message: "Unauthenticated",
		})
		return
	}

	err = service.CancelApplication(h.Api, id, userID)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, response{
			Message: err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, response{
		Message: "Application cancelled successfully",
	})
}
