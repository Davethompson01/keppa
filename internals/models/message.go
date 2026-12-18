package models

import "time"

type Message struct {
	ID        int       `json:"message_id"`
	UserID    int       `json:"user_id"`
	Job       Job       `json:"job"`
	Content   string    `json:"content"`
	Seen      bool      `json:"seen"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"deleted_at"`
}
