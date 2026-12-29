package repositary

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Davethompson01/keppa/config"
	"github.com/Davethompson01/keppa/internals/models"
)

var (
	ErrJobNotFound          = errors.New("job not found")
	ErrApplicationNotFound  = errors.New("application not found")
	ErrUnauthorized         = errors.New("you are not authorized")
	ErrJobNotOpen           = errors.New("job is not open")
	ErrApplicationProcessed = errors.New("application already processed")
	ErrCannotApplyOwnJob    = errors.New("you cannot apply to your own job")
)

// Apply submits an application for a job.
func Apply(
	api config.ApiConfig,
	job_id, user_id int, message string,

) (models.Application, error) {

	query := `
        INSERT INTO applications (
    job_id,
    user_id,
    message,
    status
)
SELECT $1::bigint, $2::bigint, $3, 'pending'
WHERE EXISTS (
    SELECT 1
    FROM jobs
    WHERE job_id = $1
      AND status = 'open'
      AND user_id <> $2
)
AND NOT EXISTS (
    SELECT 1
    FROM applications
    WHERE job_id = $1
      AND user_id = $2
)
RETURNING
    application_id,
    job_id,
    user_id,
    message,
    status,
    created_at;
    `

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var created models.Application

	err := api.DB.QueryRowContext(
		ctx,
		query,
		job_id,
		user_id,
		message,
	).Scan(
		&created.ID,
		&created.Job.ID,
		&created.UserID,
		&created.Message,
		&created.Status,
		&created.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Application{}, ErrJobNotOpen
		}

		return models.Application{}, fmt.Errorf("apply for job: %w", err)
	}

	return created, nil
}

// accepts a freelancer's application. -- client role
func Accept(
	api config.ApiConfig,
	applicationID int,
	jobOwnerID int,
) error {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	tx, err := api.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Find which job this application belongs to.
	// This is an ordinary read; it doesn't acquire a row lock.
	var jobID int

	err = tx.QueryRowContext(ctx, `
        SELECT job_id
        FROM applications
        WHERE application_id = $1
    `, applicationID).Scan(&jobID)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrApplicationNotFound
	}
	if err != nil {
		return err
	}

	// 2. Lock the job FIRST.
	var status string

	err = tx.QueryRowContext(ctx, `
        SELECT status
        FROM jobs
        WHERE job_id = $1
          AND user_id = $2
        FOR UPDATE
    `, jobID, jobOwnerID).Scan(&status)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrJobNotFound
	}
	if err != nil {
		return err
	}

	if status != "open" {
		return ErrJobNotOpen
	}

	// 3. Accept the selected application.
	var freelancerID int

	err = tx.QueryRowContext(ctx, `
        UPDATE applications
        SET status = 'accepted'
        WHERE application_id = $1
          AND job_id = $2
          AND status = 'pending'
        RETURNING user_id
    `, applicationID, jobID).Scan(&freelancerID)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrApplicationProcessed
	}
	if err != nil {
		return err
	}

	// 4. Assign the freelancer to the job.
	_, err = tx.ExecContext(ctx, `
        UPDATE jobs
        SET status = 'assigned',
            freelancer_id = $1
        WHERE job_id = $2
    `, freelancerID, jobID)

	if err != nil {
		return err
	}

	// The money must already be in escrow before work starts.
	res, err := tx.ExecContext(ctx, `
        UPDATE escrows SET provider_id = $1, status = 'IN_PROGRESS', updated_at = NOW()
        WHERE job_id = $2 AND status = 'FUNDED'
    `, freelancerID, jobID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrJobNotOpen
	}

	// 5. Reject all other pending applications.
	_, err = tx.ExecContext(ctx, `
        UPDATE applications
        SET status = 'rejected'
        WHERE job_id = $1
          AND application_id <> $2
          AND status = 'pending'
    `, jobID, applicationID)

	if err != nil {
		return err
	}

	// 6. Commit everything together.
	return tx.Commit()
}

// Reject rejects an application.
func Reject(
	api config.ApiConfig,
	applicationID int,
	jobOwnerID int,
) error {

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
        UPDATE applications a
        SET status = 'rejected'
        FROM jobs j
        WHERE a.job_id = j.job_id
          AND a.application_id = $1
          AND j.user_id = $2
          AND a.status = 'pending'
          AND j.status = 'open'
    `

	result, err := api.DB.ExecContext(
		ctx,
		query,
		applicationID,
		jobOwnerID,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrApplicationNotFound
	}

	return nil
}

// Application retrieves a specific application.
func Application(
	api config.ApiConfig,
	applicationID int,
) (models.Application, error) {

	query := `
        SELECT
            application_id,
            job_id,
            user_id,
            message,
            status,
            created_at
        FROM applications
        WHERE application_id = $1
    `

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var application models.Application

	err := api.DB.QueryRowContext(
		ctx,
		query,
		applicationID,
	).Scan(
		&application.ID,
		&application.Job.ID,
		&application.UserID,
		&application.Message,
		&application.Status,
		&application.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Application{}, ErrApplicationNotFound
	}

	if err != nil {
		return models.Application{}, err
	}

	return application, nil
}

// cancel application only if status has not been assigned
func CancelApplication(api config.ApiConfig, applicationID, userID int) error {
	query := `DELETE FROM applications WHERE application_id = $1 AND user_id = $2 AND status = 'pending'`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := api.DB.ExecContext(ctx, query, applicationID, userID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrApplicationNotFound
	}
	return nil
}

//
