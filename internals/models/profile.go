package models

type Profile struct {
	UserID       int    `json:"user_id"`
	Profile_pics string `json:"profile_pics"`
	Username     string `json:"username"`
	Role         string `json:"role"`
	Job []Job `json:"jobs"`
}
