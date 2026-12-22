package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Davethompson01/keppa.git/config"
)

type Handler struct {
	Api config.ApiConfig
}

func NewHandler(api config.ApiConfig) *Handler {
	return &Handler{
		Api: api,
	}
}

type response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func getUserID(r *http.Request) (int, bool) {
	userID, ok := r.Context().Value("userID").(int)
	return userID, ok
}
