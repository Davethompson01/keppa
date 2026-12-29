package models

import "time"

type Application_notis struct {
	ID        int       `json:"notification_id"`
	Job       Job       `json:"job"`
	Sent      bool      `json:"sent"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedAt time.Time `json:"created_at"`
}
