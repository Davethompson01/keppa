package validation

import (
	"errors"

	"github.com/Davethompson01/keppa.git/internals/models"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func ValidateJob(job models.Job) error {
	if err := validate.Struct(job); err != nil {
		return FormatValidationError(err)
	}
	return nil
}

func Application(Application models.Application) error {

	if err := validate.Struct(Application); err != nil {
		return FormatValidationError(err)
	}
	return nil
}

func Approve(Approve models.Approve) error {
	if err := validate.Struct(Approve); err != nil {
		return FormatValidationError(err)
	}
	return nil
}

func UpdatedOfferStatus(UpdatedOfferStatus models.UpdatedOfferStatus) error {
	if UpdatedOfferStatus.Job.ID <= 0 {
		return errors.New("invalid post ID")
	}

	if UpdatedOfferStatus.UserID <= 0 {
		return errors.New("invalid user ID")
	}

	return nil
}
