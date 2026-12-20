package models

type Dashboard struct {
	User Profile `json:"user"`
	Job  Job     `json:"job"`
}
