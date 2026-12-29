package service

import (
	"errors"

	"github.com/Davethompson01/keppa/config"
	validation "github.com/Davethompson01/keppa/internals"
	"github.com/Davethompson01/keppa/internals/models"
	"github.com/Davethompson01/keppa/internals/repositary"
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

	if !job.Amount.IsPositive() || job.Amount.Exponent() < -7 {
		return models.Job{}, errors.New("amount must be positive, with at most 7 decimal places")
	}

	createjob, err := repositary.CreateJob(api, job)
	if err != nil {
		return models.Job{}, err
	}

	return createjob, nil
}
