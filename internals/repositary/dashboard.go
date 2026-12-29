package repositary

import (
	"context"
	"time"

	"github.com/Davethompson01/keppa/config"
	"github.com/Davethompson01/keppa/internals/models"
)

func ShowJobs(
	api config.ApiConfig,
	userID int,
	limit int,
) ([]models.Dashboard, error) {

	query := `
        SELECT
            j.job_id,
            j.user_id,
            j.title,
            j.description,
            j.amount,
            j.status,
            j.required_role,
            j.deadline,
            j.created_at,
            u.username,
            u.profile_pics,
            u.role
        FROM jobs AS j
        INNER JOIN users AS u
            ON j.user_id = u.user_id
        WHERE j.user_id <> $1
        ORDER BY RANDOM()
        LIMIT $2
    `

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	rows, err := api.DB.QueryContext(
		ctx,
		query,
		userID,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	feeds := make([]models.Dashboard, 0)

	for rows.Next() {
		var feed models.Dashboard

		err := rows.Scan(
			&feed.Job.ID,
			&feed.User.UserID,
			&feed.Job.Title,
			&feed.Job.Description,
			&feed.Job.Amount,
			&feed.Job.Status,
			&feed.Job.RequiredRole,
			&feed.Job.Deadline,
			&feed.Job.CreatedAt,
			&feed.User.Username,
			&feed.User.ProfilePics,
			&feed.User.Role,
		)
		if err != nil {
			return nil, err
		}

		feeds = append(feeds, feed)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return feeds, nil
}

// shows availble freelancer
