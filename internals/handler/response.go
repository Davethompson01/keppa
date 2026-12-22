package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

type response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func respondJSON(w http.ResponseWriter, status int, success bool, message string, data interface{}) {

	response := response{
		Success: success,
		Message: message,
		Data:    data,
	}
	json, err := json.Marshal(response)
	if err != nil {
		log.Println("Failed to marshal JSON:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Add("Content-type", "application/json")
	w.WriteHeader(status)
	w.Write(json)

}
