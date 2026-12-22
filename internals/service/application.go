
package service

import (
	"errors"

	"github.com/Davethompson01/keppa.git/config"
	"github.com/Davethompson01/keppa.git/internals/models"
	"github.com/Davethompson01/keppa.git/internals/repositary"
)

func Apply(api config.ApiConfig, jobID, userID int, message string) (models.Application, error) {
	jobExists, err := repositary.CheckJobExist(api, jobID)
	if err != nil {
		return models.Application{}, err
	}

	if !jobExists {
		return models.Application{}, errors.New("job does not exist")
	}

	application, err := repositary.Apply(api, jobID, userID, message)
	if err != nil {
		return models.Application{}, err
	}

	return application, nil
}

func Accept(api config.ApiConfig, applicationID, jobOwner, jobID int) (string, error) {
	isJobOwner, err := repositary.IsJobOwner(api, jobOwner, jobID)
	if err != nil {
		return "", err
	}

	if !isJobOwner {
		return "", errors.New("not authorised to accept candidate")
	}

	err = repositary.Accept(api, applicationID, jobID)
	if err != nil {
		return "", err
	}

	return "User accepted", nil
}

func Reject(api config.ApiConfig, applicationID, jobOwner, jobID int) (string, error) {
	isJobOwner, err := repositary.IsJobOwner(api, jobOwner, jobID)
	if err != nil {
		return "", err
	}

	if !isJobOwner {
		return "", errors.New("not authorised to reject candidate")
	}

	err = repositary.Reject(api, applicationID, jobID)
	if err != nil {
		return "", err
	}

	return "User rejected", nil
}

func Application(api config.ApiConfig, applicationID int) (models.Application, error) {
	application, err := repositary.Application(api, applicationID)
	if err != nil {
		return models.Application{}, err
	}

	return application, nil
}

func CancelApplication(api config.ApiConfig, applicationID, userID int) error {
	return repositary.CancelApplication(api, applicationID, userID)
}
