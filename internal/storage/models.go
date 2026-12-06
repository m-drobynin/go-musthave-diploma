package storage

import (
	"context"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
)

type UsersDBProvider interface {
	Create(ctx context.Context, login string, passwordHash string) (*model.User, error)
	GetByLogin(ctx context.Context, login string) (*model.User, error)
	AddPoints(ctx context.Context, login string, points float64) error
}

type OrdersDBProvider interface {
	Create(ctx context.Context, login string, orderNumber string) (*model.Order, error)
	GetUserOrders(ctx context.Context, login string) (*[]model.Order, error)
	UpdateStatus(ctx context.Context, orderNumber string, status string) error
	UpdateAccural(ctx context.Context, orderNumber string, accural float64) error
}

type WithdrawalsDBProvider interface {
	Create(ctx context.Context, login string, orderNumber string, sum float64) error
	GetUserWithdrawals(ctx context.Context, login string) (*[]model.Withdrawal, error)
	GetUserWithdrawalSum(ctx context.Context, login string) (float64, error)
}
