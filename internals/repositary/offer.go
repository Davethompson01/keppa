package repositary

import (
	"github.com/Davethompson01/keppa.git/config"
	"github.com/Davethompson01/keppa.git/internals/models"
)

func UpdateOffer(api config.ApiConfig, offer models.Application) (error) {
	query := `UPDATE applications SET offer = $1 WHERE job_id = $2`

	_, err := api.DB.Exec(query, offer.Offer, offer.Job.ID)
	return err
}