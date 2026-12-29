package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Job struct {
	ID           int             `json:"job_id"`
	UserID       int             `json:"user_id"`
	Title        string          `json:"title" validate:"required,min=8"`
	Description  string          `json:"description" validate:"required,min=8"`
	Amount       decimal.Decimal `json:"amount"`
	EscrowID     int64           `json:"escrow_id,omitempty"`
	Role         string          `json:"role"`
	ClientID     int             `json:"client_id"`
	Employee     int             `json:"employee"`
	Applied      int             `json:"applied"`
	RequiredRole string          `json:"requiredRole"`
	Status       string          `json:"status"`
	Deadline     time.Time       `json:"deadline" validate:"required"`
	CreatedAt    time.Time       `json:"created_at"`
}

type JobResponse struct {
	User Profile `json:"user"`
	Job  Job     `json:"job"`
}
