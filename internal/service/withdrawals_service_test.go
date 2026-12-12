package service

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
	"github.com/stretchr/testify/require"
)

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
		CurrentPoints: 100,
	}, nil)
	withdrawalsDB.EXPECT().GetUserWithdrawalSum(gomock.Any(), userLogin).Return(float64(200), nil)

	res, err := service.GetUserBalance(t.Context(), userLogin)
	require.NoError(t, err)
	require.Equal(t, res.CurrentPoints, float64(100))
	require.Equal(t, res.WithdrawnPoints, float64(200))
}

func TestWithdrawalsServiceWithdrawNoUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)
	withdrawalsDB := mocks.NewMockWithdrawalsDBProvider(ctrl)

	service := NewWithdrawalsServiceImpl(withdrawalsDB, usersDB)

	usersDB.EXPECT().GetByLogin(gomock.Any(), userLogin).Return(nil, model.ErrDBNotFound)

	err := service.Withdraw(t.Context(), userLogin, "order_number", float64(100))
	require.Error(t, err)
}

func TestWithdrawalsServiceWithdrawInsufficientBalance(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)
	withdrawalsDB := mocks.NewMockWithdrawalsDBProvider(ctrl)

	service := NewWithdrawalsServiceImpl(withdrawalsDB, usersDB)

	usersDB.EXPECT().GetByLogin(gomock.Any(), userLogin).Return(&model.User{
		Login:         userLogin,
		CurrentPoints: 100,
	}, nil)

	err := service.Withdraw(t.Context(), userLogin, "order_number", float64(100500))
	require.Equal(t, model.ErrInsufficientBalance, err)
}

func TestWithdrawalsServiceWithdrawSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)
	withdrawalsDB := mocks.NewMockWithdrawalsDBProvider(ctrl)

	service := NewWithdrawalsServiceImpl(withdrawalsDB, usersDB)
	orderNumber := "order_number"

	usersDB.EXPECT().GetByLogin(gomock.Any(), userLogin).Return(&model.User{
		Login:         userLogin,
		CurrentPoints: 100500,
	}, nil)
	withdrawalsDB.EXPECT().Create(gomock.Any(), userLogin, orderNumber, float64(100))

	err := service.Withdraw(t.Context(), userLogin, orderNumber, float64(100))
	require.NoError(t, err)
}
