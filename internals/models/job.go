package models

import "time"

type Job struct {
	ID           int       `json:"job_id"`
	UserID       int       `json:"user_id"`
	Title        string    `json:"title" validate:"required,min=8"`
	Description  string    `json:"description" validate:"required,min=8"`
	Amount       int       `json:"amount" validate:"required"`
	Role         string    `json:"role" validate:"required"`
	ClientID     int       `json:"client_id"`
	Employee     int       `json:"employee"`
	Applied      int       `json:"applied"`
	RequiredRole string    `json:"requiredRole"`
	Status       string    `json:"status"`
	Deadline     time.Time `json:"deadline" validate:"required"`
	CreatedAt    time.Time `json:"created_at"`
}

type JobResponse struct {
	User Profile `json:"user"`
	Job  Job     `json:"job"`
}


