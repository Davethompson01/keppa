package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"github.com/Davethompson01/keppa/internals/service"
)

type contextKey string

const ClaimsKey contextKey = "claims"

// JWTMiddleware reads "Authorization: Bearer <our token>".
func JWTMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			http.Error(w, "Missing token", http.StatusUnauthorized)
			return
		}
		claims, err := service.ValidateToken(token)
		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ClaimsKey, claims)))
	})
}

// Admin checks the database on every request, so revoking access is immediate.
func Admin(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var admin bool
			if c, ok := r.Context().Value(ClaimsKey).(*service.Claims); ok {
				_ = db.QueryRowContext(r.Context(), `SELECT is_admin FROM users WHERE id=$1`, c.UserID).Scan(&admin)
			}
			if !admin {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
