package model

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type TokenClaims struct {
	jwt.RegisteredClaims
	Login string
}

type User struct {
	Login         string
	CurrentPoints float64
	PasswordHash  string
}

type UserBalance struct {
	CurrentPoints   float64 `json:"current"`
	WithdrawnPoints float64 `json:"withdrawn"`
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

	AccrualStatusRegistered = "REGISTERED"
	AccrualStatusProcessing = "PROCESSING"
	AccrualStatusInvalid    = "INVALID"
	AccrualStatusProcessed  = "PROCESSED"
)

type Order struct {
	Number     string    `json:"number"`
	Login      string    `json:"-"`
	Status     string    `json:"status"`
	Accrual    float64   `json:"accrual,omitempty"`
	UploadedAt time.Time `json:"uploaded_at"`
}

type Withdrawal struct {
	OrderNumber string    `json:"order"`
	Login       string    `json:"-"`
	Sum         float64   `json:"sum"`
	ProcessedAt time.Time `json:"processed_at"`
}
