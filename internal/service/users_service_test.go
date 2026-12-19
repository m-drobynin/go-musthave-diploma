package service

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
	"github.com/stretchr/testify/require"
)

const jwtSecret = "jwt_secret"

func TestUsersServiceRegisterIncorrectLogin(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)

	service := NewUsersServiceImpl(usersDB, jwtSecret)
	_, err := service.Register(t.Context(), "", "")

	require.Error(t, err)
}

func TestUsersServiceRegisterSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)

	service := NewUsersServiceImpl(usersDB, jwtSecret)

	usersDB.EXPECT().Create(gomock.Any(), userLogin, gomock.Any()).Return(&model.User{
		Login: userLogin,
	}, nil)

	res, err := service.Register(t.Context(), userLogin, "password")

	require.NoError(t, err)
	require.Equal(t, userLogin, res.User.Login)
	require.NotEmpty(t, res.Token)
}

func TestUsersServiceLoginIncorrectLogin(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)

	service := NewUsersServiceImpl(usersDB, jwtSecret)
	_, err := service.Login(t.Context(), "", "")

	require.Error(t, err)
}

func TestUsersServiceLoginUserNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)

	service := NewUsersServiceImpl(usersDB, jwtSecret)

	usersDB.EXPECT().GetByLogin(gomock.Any(), userLogin).Return(nil, model.ErrInvalidLogin)

	_, err := service.Login(t.Context(), userLogin, "password")
	require.Error(t, model.ErrInvalidLogin, err)
}

func TestUsersServiceLoginIncorrectPassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)

	service := NewUsersServiceImpl(usersDB, jwtSecret)

	usersDB.EXPECT().GetByLogin(gomock.Any(), userLogin).Return(&model.User{
		Login:        userLogin,
		PasswordHash: "random_string",
	}, nil)

	_, err := service.Login(t.Context(), userLogin, "password")
	require.Error(t, model.ErrInvalidLogin, err)
}

func TestUsersServiceLoginSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)

	service := NewUsersServiceImpl(usersDB, jwtSecret)
	pw := "password"
	pwHash, err := hashPassword(pw)

	require.NoError(t, err)

	usersDB.EXPECT().GetByLogin(gomock.Any(), userLogin).Return(&model.User{
		Login:        userLogin,
		PasswordHash: pwHash,
	}, nil)

	res, err := service.Login(t.Context(), userLogin, pw)
	require.NoError(t, err)
	require.Equal(t, userLogin, res.User.Login)
	require.NotEmpty(t, res.Token)
}

func TestUsersServiceGetUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)

	service := NewUsersServiceImpl(usersDB, jwtSecret)

	usersDB.EXPECT().GetByLogin(gomock.Any(), userLogin).Return(&model.User{
		Login: userLogin,
	}, nil)

	res, err := service.GetUser(t.Context(), userLogin)
	require.NoError(t, err)
	require.Equal(t, userLogin, res.Login)
}

func TestUsersServiceAuthenticateUserInvalidData(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)

	service := NewUsersServiceImpl(usersDB, jwtSecret)

	_, err := service.AuthenticateUser(t.Context(), "random_string")
	require.Error(t, err)
}

func TestUsersServiceAuthenticateUserSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersDB := mocks.NewMockUsersDBProvider(ctrl)

	service := NewUsersServiceImpl(usersDB, jwtSecret)
	token, err := service.buildJWT(userLogin)
	require.NoError(t, err)

	usersDB.EXPECT().GetByLogin(gomock.Any(), userLogin).Return(&model.User{
		Login: userLogin,
	}, nil)

	res, err := service.AuthenticateUser(t.Context(), token)
	require.NoError(t, err)
	require.Equal(t, userLogin, res.Login)
}
