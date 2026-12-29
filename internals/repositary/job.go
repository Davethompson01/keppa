package repositary

import (
	"context"
	"time"

	"github.com/Davethompson01/keppa/config"
	"github.com/Davethompson01/keppa/internals/models"
)

// CreateJob creates the job and its unfunded escrow together.
// The job stays hidden ("pending_payment") until the client's Pi payment completes.
func CreateJob(api config.ApiConfig, job models.Job) (models.Job, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := api.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.Job{}, err
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
		INSERT INTO jobs (user_id, title, description, amount, required_role, deadline)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING job_id, status, created_at`,
		job.UserID, job.Title, job.Description, job.Amount, job.RequiredRole, job.Deadline,
	).Scan(&job.ID, &job.Status, &job.CreatedAt)
	if err != nil {
		return models.Job{}, err
	}

	err = tx.QueryRowContext(ctx, `
		INSERT INTO escrows (job_id, client_id, amount, status)
		VALUES ($1, $2, $3, 'AWAITING_FUNDING') RETURNING id`,
		job.ID, job.UserID, job.Amount,
	).Scan(&job.EscrowID)
	if err != nil {
		return models.Job{}, err
	}

	return job, tx.Commit()
}

func CheckJobExist(api config.ApiConfig, jobID int) (bool, error) {
	query := `SELECT EXISTS (
        SELECT 1 FROM jobs WHERE job_id = $1
    )`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var exists bool

	err := api.DB.QueryRowContext(ctx, query, jobID).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func IsJobOwner(api config.ApiConfig, userID int, jobID int) (bool, error) {

	query := `SELECT EXISTS (
	SELECT 1 FROM jobs WHERE job_id = $1 and user_id = $2
	)`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var exists bool

	err := api.DB.QueryRowContext(ctx, query, jobID, userID).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil

}

// get the created job by the client

func CreatedJobs(api config.ApiConfig, userID int) ([]models.JobResponse, error) {
	query := `SELECT job_id, title, description, amount, required_role, status, deadline, created_at FROM jobs where user_id = $1`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// var job models.Job

	rows, err := api.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return []models.JobResponse{}, err
	}

	defer rows.Close()
	jobs := make([]models.JobResponse, 0)
	for rows.Next() {
		var job models.JobResponse

		err := rows.Scan(
			&job.Job.ID,
			&job.Job.Title,
			&job.Job.Description,
			&job.Job.Amount,
			&job.Job.Role,
			&job.Job.Status,
			&job.Job.Deadline,
			&job.Job.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)

	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return jobs, nil
}
