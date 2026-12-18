package models

type Apply struct {
	ID     int `json:"application_id"`
	UserID int `json:"user_id"`
	Job    Job `json:"job"`
}

type Approve struct {
	ID     int `json:"application_id"`
	UserID int `json:"user_id"`
	Job    Job `json:"job"`
}

type Cancel struct {
	ID     int `json:"application_id"`
	UserID int `json:"user_id"`
	Job    Job `json:"job"`
}

type ApplicationReponse struct {
	ID     int `json:"application_id"`
	UserID int `json:"user_id"`
	Job    Job `json:"job"`
}

type FlagDispute struct {
	ID     int `json:"application_id"`
	UserID int `json:"user_id"`
	Job    Job `json:"job"`
}

type UpdatedOfferStatus struct {
	ID     int `json:""`
	UserID int `json:"user_id"`
	Job    Job `json:"job"`
}
