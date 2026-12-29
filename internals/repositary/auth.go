package repositary

import (
	"context"

	"github.com/Davethompson01/keppa/config"
	"github.com/Davethompson01/keppa/internals/models"
)

// UpsertPiUser creates the user on first login and keeps the username fresh.
func UpsertPiUser(ctx context.Context, api config.ApiConfig, uid, username string) (models.Profile, error) {
	u := models.Profile{UID: uid}
	err := api.DB.QueryRowContext(ctx, `
		INSERT INTO users (pi_uid, pi_username) VALUES ($1, $2)
		ON CONFLICT (pi_uid) DO UPDATE SET pi_username = EXCLUDED.pi_username, updated_at = NOW()
		RETURNING id, pi_username, profile_pics, role`, uid, username,
	).Scan(&u.UserID, &u.Username, &u.ProfilePics, &u.Role)
	return u, err
}
