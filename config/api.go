package config

import (
	"database/sql"

	"github.com/Davethompson01/keppa/internals/pi"
)

type ApiConfig struct {
	DB *sql.DB
	Pi *pi.Client
}
