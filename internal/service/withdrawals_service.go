package service

import (
	"context"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/storage"
)

type WithdrawalsService interface {
	GetUserWithdrawals(ctx context.Context, login string) (*[]model.Withdrawal, error)
	Withdraw(ctx context.Context, login string, orderNumber string, sum float64) error
	GetUserBalance(ctx context.Context, login string) (*model.UserBalance, error)
}

type WithdrawalsServiceImpl struct {
	db           storage.WithdrawalsDBProvider
	usersService UsersService
}

func NewWithdrawalsServiceImpl(db storage.WithdrawalsDBProvider, usersService UsersService) *WithdrawalsServiceImpl {
	service := &WithdrawalsServiceImpl{
		db:           db,
		usersService: usersService,
	}

	return service
}

func (service *WithdrawalsServiceImpl) GetUserWithdrawals(ctx context.Context, login string) (*[]model.Withdrawal, error) {
	return service.db.GetUserWithdrawals(ctx, login)
}

func (service *WithdrawalsServiceImpl) GetUserBalance(ctx context.Context, login string) (*model.UserBalance, error) {
	user, err := service.usersService.GetUser(ctx, login)

	if err != nil {
		return nil, err
	}

	sum, err := service.db.GetUserWithdrawalSum(ctx, login)

	if err != nil {
		return nil, err
	}

	balance := &model.UserBalance{
		CurrentPoints:   user.CurrentPoints,
		WithdrawnPoints: sum,
	}

	return balance, nil
}

func (service *WithdrawalsServiceImpl) Withdraw(ctx context.Context, login string, orderNumber string, sum float64) error {
	user, err := service.usersService.GetUser(ctx, login)

	if err != nil {
		return err
	}

	if sum > user.CurrentPoints {
		return model.ErrInsufficientBalance
	}

	return service.db.Create(ctx, login, orderNumber, sum)
}
