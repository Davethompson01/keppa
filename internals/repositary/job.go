package repositary

import (
	"context"
	"time"

	"github.com/Davethompson01/keppa.git/config"
	"github.com/Davethompson01/keppa.git/internals/models"
)

func CreateJob(api config.ApiConfig, job models.Job) (models.Job, error) {
	query := `INSERT INTO jobs(user_id, title, description, amount, status, requiredRole, deadline) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING *`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var createdJob models.Job
	err := api.DB.QueryRowContext(ctx, query, job.UserID, job.Title, job.Description, job.Amount, job.Status, job.RequiredRole, job.Deadline).Scan(&createdJob.UserID, &createdJob.Title, &createdJob.Description, &createdJob.Amount, &createdJob.Status, &createdJob.RequiredRole, &createdJob.Deadline)
	if err != nil {
		return models.Job{}, err
	}
	return createdJob, nil
}

// func CheckJobExist(api config.ApiConfig, jod_id int) (string, error) {
// 	query := `SELECT EXIST (
// 					SELECT 1 FROM jobs WHERE job_id = $1 and status = 'ongoing'
// 				)`

// 	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
// 	defer cancel()

// 	var 
// }
