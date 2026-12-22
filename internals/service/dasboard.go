package service

import (
	"github.com/Davethompson01/keppa.git/config"
	"github.com/Davethompson01/keppa.git/internals/models"
	"github.com/Davethompson01/keppa.git/internals/repositary"
)


// fetch dasboard
func Dashboard(api config.ApiConfig, userID, limit int) ([]models.Dashboard, error){
	dashboard, err := repositary.ShowJobs(api, userID, limit)
	if err != nil {
		return nil, err
	}

	return dashboard, nil
}

