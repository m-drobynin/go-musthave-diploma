package service

import (
	"context"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
)

type WithdrawalsService interface {
	GetUserWithdrawals(ctx context.Context, login string) (*[]model.Withdrawal, error)
	Withdraw(ctx context.Context, login string, orderNumber string, sum float64) (*model.Withdrawal, error)
}
