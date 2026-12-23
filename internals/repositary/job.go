package repositary

import (
	"context"
	"time"

	"github.com/Davethompson01/keppa.git/config"
	"github.com/Davethompson01/keppa.git/internals/models"
)

func CreateJob(api config.ApiConfig, job models.Job) (models.Job, error) {
	query := `
        INSERT INTO jobs (
            user_id,
            title,
            description,
            amount,
            status,
            required_role,
            deadline
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING job_id, user_id, title, description,
                  amount, status, required_role, deadline, created_at
    `

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var createdJob models.Job

	err := api.DB.QueryRowContext(
		ctx,
		query,
		job.UserID,
		job.Title,
		job.Description,
		job.Amount,
		job.Status,
		job.RequiredRole,
		job.Deadline,
	).Scan(
		&createdJob.ID,
		&createdJob.UserID,
		&createdJob.Title,
		&createdJob.Description,
		&createdJob.Amount,
		&createdJob.Status,
		&createdJob.RequiredRole,
		&createdJob.Deadline,
		&createdJob.CreatedAt,
	)

	if err != nil {
		return models.Job{}, err
	}

	return createdJob, nil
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

	err := api.DB.QueryRowContext(ctx, query, jobID).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil

}

// Cancel cancels a job owned by the authenticated user.
func Cancel(
	api config.ApiConfig,
	jobID int,
	userID int,
) error {

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
        UPDATE jobs
        SET status = 'cancelled'
        WHERE job_id = $1
          AND user_id = $2
          AND status = 'open'
    `

	result, err := api.DB.ExecContext(
		ctx,
		query,
		jobID,
		userID,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrJobNotFound
	}

	return nil
}

// checks if the job status has been assigned

func CheckAssignedJob(api config.ApiConfig, job_id int) (string, error) {
	query := `	
				SELECT status from jobs where job_id = $1
		`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var status string

	err := api.DB.QueryRowContext(ctx, query, job_id).Scan(&status)
	if err != nil {
		return status, err
	}

	return status, nil
}

// get the created job by the client

func CreatedJobs(api config.ApiConfig, userID int) ([]models.JobResponse, error) {
	query := `SELECT title, description, amount, status, required_role, deadline FROM jobs where user_id = $1`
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

// update job status to completed -- freelancer

func UpdateJobStatusCompleted(api config.ApiConfig, job_id, user_id int) error {
	query := `UPDATE jobs SET status = 'completed' where job_id = $1 and user_id $2`
	// ctx, Cancel := context.WithTimeout(context.Background(), 3*time.Second)
	// defer Cancel()
	_, err := api.DB.Exec(query, user_id)
	return err
}


// reject clients work



// agreement approve on client sides

func JobApproved(api config.ApiConfig, job_id, user_id int) error {
	query := `UPDATE jobs SET status = 'approved' where job_id = $1 and user_id $2`
	// ctx, Cancel := context.WithTimeout(context.Background(), 3*time.Second)
	// defer Cancel()
	_, err := api.DB.Exec(query, user_id)
	return err
}