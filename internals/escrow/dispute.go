package escrow

import (
	"context"
	"time"

	"github.com/Davethompson01/keppa.git/config"
)

// report dispute to our customer care
func ReportDispute(api config.ApiConfig, userID, job_id int) error {
	dispute := `INSERT INTO dispute(user_id, job_id, message, status, update)
	 	VALUES($1,$2,$3,$4,$5)
	`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := api.DB.Exec(dispute, ctx, userID, job_id)
	return err
}



// forward mail to dave31875357 after each dispute every24 until resolved
func ForwardDispute(api config.ApiConfig){

}


// resolve dispute

func ResolveDispute(api config.ApiConfig, userID int){

}


// is there an active dispute



// does dispite exist




