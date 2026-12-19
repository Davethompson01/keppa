package models

import "time"

type Offer struct {
	ID           int          `json:"offer_id"`
	Conversation conversation `json:"conversation"`
	Job          Job          `json:"job"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}
