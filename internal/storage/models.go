package storage

import (
	"context"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/shopspring/decimal"
)

type UsersDBProvider interface {
	Create(ctx context.Context, login string, passwordHash string) (*model.User, error)
	GetByLogin(ctx context.Context, login string) (*model.User, error)
}

type OrdersDBProvider interface {
	Create(ctx context.Context, login string, orderNumber string) (*model.Order, error)
	GetUserOrders(ctx context.Context, login string) (*[]model.Order, error)
	GetUnprocessedOrders(ctx context.Context) (*[]model.Order, error)
	GetOrder(ctx context.Context, orderNumber string) (*model.Order, error)
	UpdateOrder(ctx context.Context, orderNumber string, login string, status string, accrual decimal.Decimal) error
}

type WithdrawalsDBProvider interface {
	Create(ctx context.Context, login string, orderNumber string, sum decimal.Decimal) error
	GetUserWithdrawals(ctx context.Context, login string) (*[]model.Withdrawal, error)
	GetUserWithdrawalSum(ctx context.Context, login string) (decimal.Decimal, error)
	GetByOrderNumber(ctx context.Context, orderNumber string) (*model.Withdrawal, error)
}
