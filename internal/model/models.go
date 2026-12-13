package model

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/shopspring/decimal"
)

type TokenClaims struct {
	jwt.RegisteredClaims
	Login string
}

type User struct {
	Login         string
	CurrentPoints decimal.Decimal
	PasswordHash  string
}

type UserBalance struct {
	CurrentPoints   decimal.Decimal `json:"current"`
	WithdrawnPoints decimal.Decimal `json:"withdrawn"`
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
	Number     string          `json:"number"`
	Login      string          `json:"-"`
	Status     string          `json:"status"`
	Accrual    decimal.Decimal `json:"accrual,omitempty"`
	UploadedAt time.Time       `json:"uploaded_at"`
}

type Withdrawal struct {
	OrderNumber string          `json:"order"`
	Login       string          `json:"-"`
	Sum         decimal.Decimal `json:"sum"`
	ProcessedAt time.Time       `json:"processed_at"`
}
