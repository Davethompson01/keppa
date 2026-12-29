package models

import "time"

type Profile struct {
	UserID      int       `json:"user_id"`
	ProfilePics string    `json:"profile_pics"`
	UID         string    `json:"uid"`
	Username    string    `json:"username"`
	Role        string    `json:"role"`
	Job         []Job     `json:"jobs"`
	CreatedAt   time.Time `json:"acreated_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
