package models

import "time"

type Auth struct {
	UserID       int       `json:"user_id"`
	Profile_pics string    `json:"profile_pics"`
	UID          string    `json:"uid"`
	Username     string    `json:"username"`
	Role         string    `json:"role"`
	Job          []Job     `json:"jobs"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
