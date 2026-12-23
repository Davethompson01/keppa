package auth

import "time"

type User struct {
	ID        int       `json:"user_id"`
	Username  string    `json:"username"`
	UID       string    `json:"uid"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"deleted_at"`
}
