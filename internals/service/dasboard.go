package service

import (
	"github.com/Davethompson01/keppa/config"
	"github.com/Davethompson01/keppa/internals/models"
	"github.com/Davethompson01/keppa/internals/repositary"
)

// fetch dasboard
func Dashboard(api config.ApiConfig, userID, limit int) ([]models.Dashboard, error) {
	dashboard, err := repositary.ShowJobs(api, userID, limit)
	if err != nil {
		return nil, err
	}

	return dashboard, nil
}
