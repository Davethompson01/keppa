package service

import (
	"errors"

	"github.com/Davethompson01/keppa.git/config"
	validation "github.com/Davethompson01/keppa.git/internals"
	"github.com/Davethompson01/keppa.git/internals/models"
	"github.com/Davethompson01/keppa.git/internals/repositary"
)

var (
	ErrJobNotFound             = errors.New("job not found")
	ErrUnauthorized            = errors.New("you are not authorized")
	ErrJobNotOpen              = errors.New("job is not open")
	ErrApplicationProcessed    = errors.New("application already processed")
	ErrCannotApplyOwnJob       = errors.New("you cannot apply to your own job")
	ErrCannotcancelAssignedJob = errors.New("job has already been assigned")
)

func CreateJob(api config.ApiConfig, job models.Job) (models.Job, error) {
	validateJob := validation.ValidateJob(job)
	if validateJob != nil {
		return models.Job{}, validateJob
	}

	createjob, err := repositary.CreateJob(api, job)
	if err != nil {
		return models.Job{}, err
	}

	return createjob, nil
}

func CancelJob(api config.ApiConfig, job_id, user_id int) (string, error) {

	owner, err := repositary.IsJobOwner(api, user_id, job_id)
	if err != nil {
		return ErrJobNotFound.Error(), err
	}
	if !owner {
		return ErrUnauthorized.Error(), err
	}
	isAssigned, err := repositary.CheckAssignedJob(api, job_id)
	if err != nil {
		return err.Error(), err
	}
	if isAssigned == "assigned" {
		return ErrCannotcancelAssignedJob.Error(), err
	}

	err = repositary.Cancel(api, job_id, user_id)
	if err != nil {
		return "", err
	}

	return "Job opening has been cancelled", nil
}

func UpdateJobStatusCompleted(api config.ApiConfig, jobID, userID int) error {
	owner, err := repositary.IsJobOwner(api, userID, jobID)
	if err != nil {
		return err
	}
	if !owner {
		return ErrUnauthorized
	}
	err = repositary.UpdateJobStatusCompleted(api, jobID, userID)
	if err != nil {
		return err
	}

	return nil
}
