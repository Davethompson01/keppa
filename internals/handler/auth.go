package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/Davethompson01/keppa/config"
	"github.com/Davethompson01/keppa/internals/pi"
	"github.com/Davethompson01/keppa/internals/repositary"
	"github.com/Davethompson01/keppa/internals/service"
)

// PiAuthHandler swaps a Pi access token for our own session token.
func  PiAuthHandler(api config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AccessToken string `json:"access_token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.AccessToken) == "" {
			respondJSON(w, http.StatusBadRequest, false, "Pi access token required", nil)
			return
		}

		me, err := api.Pi.Me(r.Context(), req.AccessToken)
		if errors.Is(err, pi.ErrInvalidToken) {
			respondJSON(w, http.StatusUnauthorized, false, "Authentication failed", nil)
			return
		}
		if err != nil {
			log.Printf("pi auth: %v", err)
			respondJSON(w, http.StatusBadGateway, false, "Could not reach Pi, try again", nil)
			return
		}

		user, err := repositary.UpsertPiUser(r.Context(), api, me.UID, me.Username)
		if err != nil {
			log.Printf("pi auth: %v", err)
			respondJSON(w, http.StatusInternalServerError, false, "Login failed", nil)
			return
		}
		token, err := service.GenerateToken(user.UserID, user.Role)
		if err != nil {
			respondJSON(w, http.StatusInternalServerError, false, "Login failed", nil)
			return
		}
		respondJSON(w, http.StatusOK, true, "Authentication successful",
			map[string]any{"token": token, "user": user})
	}
}
