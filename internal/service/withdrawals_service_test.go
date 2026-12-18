package service

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

const orderNumber = "order_number"

func TestWithdrawalsServiceGetUserWithdrawals(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)
	withdrawalsDB := mocks.NewMockWithdrawalsDBProvider(ctrl)

	service := NewWithdrawalsServiceImpl(withdrawalsDB, usersDB)

	withdrawalsMock := []model.Withdrawal{
		{
			OrderNumber: "number_1",
		},
		{
			OrderNumber: "number_2",
		},
	}

	withdrawalsDB.EXPECT().GetUserWithdrawals(gomock.Any(), userLogin).Return(&withdrawalsMock, nil)
	res, err := service.GetUserWithdrawals(t.Context(), userLogin)
	require.NoError(t, err)
	require.Equal(t, res, &withdrawalsMock)
}

func TestWithdrawalsServiceGetUserBalanceNoUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)
	withdrawalsDB := mocks.NewMockWithdrawalsDBProvider(ctrl)

	service := NewWithdrawalsServiceImpl(withdrawalsDB, usersDB)

	usersDB.EXPECT().GetByLogin(gomock.Any(), userLogin).Return(nil, model.ErrDBNotFound)

	_, err := service.GetUserBalance(t.Context(), userLogin)
	require.Error(t, err)
}

func TestWithdrawalsServiceGetUserBalanceSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)
	withdrawalsDB := mocks.NewMockWithdrawalsDBProvider(ctrl)

	service := NewWithdrawalsServiceImpl(withdrawalsDB, usersDB)

	usersDB.EXPECT().GetByLogin(gomock.Any(), userLogin).Return(&model.User{
		Login:         userLogin,
		CurrentPoints: decimal.NewFromInt(100),
	}, nil)
	withdrawalsDB.EXPECT().GetUserWithdrawalSum(gomock.Any(), userLogin).Return(decimal.NewFromInt(200), nil)

	res, err := service.GetUserBalance(t.Context(), userLogin)
	require.NoError(t, err)
	require.Equal(t, res.CurrentPoints, decimal.NewFromInt(100))
	require.Equal(t, res.WithdrawnPoints, decimal.NewFromInt(200))
}

func TestWithdrawalsServiceWithdrawConflict(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)
	withdrawalsDB := mocks.NewMockWithdrawalsDBProvider(ctrl)

	service := NewWithdrawalsServiceImpl(withdrawalsDB, usersDB)

	withdrawalsDB.EXPECT().Create(gomock.Any(), userLogin, orderNumber, decimal.NewFromInt(100)).Return(model.ErrWithdrawalAlreadyExists)
	withdrawalsDB.EXPECT().GetByOrderNumber(gomock.Any(), orderNumber).Return(&model.Withdrawal{
		Sum:   decimal.NewFromInt(200),
		Login: "another_user",
	}, nil)

	err := service.Withdraw(t.Context(), userLogin, orderNumber, decimal.NewFromInt(100))
	require.Equal(t, model.ErrWithdrawalConflict, err)
}

func TestWithdrawalsServiceWithdrawAlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)
	withdrawalsDB := mocks.NewMockWithdrawalsDBProvider(ctrl)

	service := NewWithdrawalsServiceImpl(withdrawalsDB, usersDB)

	withdrawalsDB.EXPECT().Create(gomock.Any(), userLogin, orderNumber, decimal.NewFromInt(100)).Return(model.ErrWithdrawalAlreadyExists)
	withdrawalsDB.EXPECT().GetByOrderNumber(gomock.Any(), orderNumber).Return(&model.Withdrawal{
		Sum:   decimal.NewFromInt(100),
		Login: userLogin,
	}, nil)

	err := service.Withdraw(t.Context(), userLogin, orderNumber, decimal.NewFromInt(100))
	require.NoError(t, err)
}

func TestWithdrawalsServiceWithdrawSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)
	withdrawalsDB := mocks.NewMockWithdrawalsDBProvider(ctrl)

	service := NewWithdrawalsServiceImpl(withdrawalsDB, usersDB)

	withdrawalsDB.EXPECT().Create(gomock.Any(), userLogin, orderNumber, decimal.NewFromInt(100)).Return(nil)

	err := service.Withdraw(t.Context(), userLogin, orderNumber, decimal.NewFromInt(100))
	require.NoError(t, err)
}
