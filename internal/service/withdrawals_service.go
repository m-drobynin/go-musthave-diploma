package service

import (
	"context"
	"errors"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/storage"
	"github.com/shopspring/decimal"
)

type WithdrawalsService interface {
	GetUserWithdrawals(ctx context.Context, login string) (*[]model.Withdrawal, error)
	Withdraw(ctx context.Context, login string, orderNumber string, sum decimal.Decimal) error
	GetUserBalance(ctx context.Context, login string) (*model.UserBalance, error)
}

type WithdrawalsServiceImpl struct {
	withdrawalsDB storage.WithdrawalsDBProvider
	usersDB       storage.UsersDBProvider
}

func NewWithdrawalsServiceImpl(withdrawalsDB storage.WithdrawalsDBProvider, usersDB storage.UsersDBProvider) *WithdrawalsServiceImpl {
	service := &WithdrawalsServiceImpl{
		withdrawalsDB: withdrawalsDB,
		usersDB:       usersDB,
	}

	return service
}

func (service *WithdrawalsServiceImpl) GetUserWithdrawals(ctx context.Context, login string) (*[]model.Withdrawal, error) {
	return service.withdrawalsDB.GetUserWithdrawals(ctx, login)
}

func (service *WithdrawalsServiceImpl) GetUserBalance(ctx context.Context, login string) (*model.UserBalance, error) {
	user, err := service.usersDB.GetByLogin(ctx, login)

	if err != nil {
		return nil, err
	}

	sum, err := service.withdrawalsDB.GetUserWithdrawalSum(ctx, login)

	if err != nil {
		return nil, err
	}

	balance := &model.UserBalance{
		CurrentPoints:   user.CurrentPoints,
		WithdrawnPoints: sum,
	}

	return balance, nil
}

func (service *WithdrawalsServiceImpl) Withdraw(ctx context.Context, login string, orderNumber string, sum decimal.Decimal) error {
	if sum.LessThanOrEqual(decimal.Zero) {
		return model.ErrIncorrectSum
	}

	err := service.withdrawalsDB.Create(ctx, login, orderNumber, sum)

	if err != nil {
		if errors.Is(err, model.ErrWithdrawalAlreadyExists) {
			withdrawal, err := service.withdrawalsDB.GetByOrderNumber(ctx, orderNumber)

			if err != nil {
				return err
			}

			if withdrawal.Login == login && sum.Equal(withdrawal.Sum) {
				return nil
			}

			return model.ErrWithdrawalConflict
		}

		return err
	}

	return nil
}
