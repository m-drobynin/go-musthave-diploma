package model

import "time"

type User struct {
	UserID          string
	Login           string
	CurrentPoints   float64
	WithdrawnPoints float64
}

type LoginResult struct {
	User  User
	Token string
}

const (
	OrderStatusNew        = "NEW"
	OrderStatusProcessing = "PROCESSING"
	OrderStatusInvalid    = "INVALID"
	OrderStatusProcessed  = "PROCESSED"
)

type Order struct {
	Number     string    `json:"number"`
	Status     string    `json:"status"`
	Accural    float64   `json:"accural"`
	UploadedAt time.Time `json:"uploaded_at"`
}

type Withdrawal struct {
	OrderNumber string    `json:"order"`
	Sum         float64   `json:"sum"`
	ProcessedAt time.Time `json:"processed_at"`
}
