package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
	"github.com/stretchr/testify/require"
)

const userLogin = "user_login"
const jwtToken = "jwt_token"

func TestLoginUserBadRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersService := mocks.NewMockUsersService(ctrl)
	handler := BuildLoginUserHandler(usersService)

	r := httptest.NewRequest(http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusBadRequest, w.Result().StatusCode)
}

func TestLoginUserUnauthorized(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersService := mocks.NewMockUsersService(ctrl)
	handler := BuildLoginUserHandler(usersService)

	request := LoginRequest{
		Login:    "login",
		Password: "password",
	}
	reqJSONBytes, _ := json.Marshal(request)
	reader := bytes.NewReader(reqJSONBytes)

	r := httptest.NewRequest(http.MethodPost, "/", reader)
	r.Header.Add("Content-Type", "application/json")
	w := httptest.NewRecorder()

	usersService.EXPECT().Login(gomock.Any(), request.Login, request.Password).Return(nil, model.ErrInvalidLogin)

	handler(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Result().StatusCode)
}

func TestLoginUserSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersService := mocks.NewMockUsersService(ctrl)
	handler := BuildLoginUserHandler(usersService)

	request := LoginRequest{
		Login:    "login",
		Password: "password",
	}
	reqJSONBytes, err := json.Marshal(request)
	require.NoError(t, err)
	reader := bytes.NewReader(reqJSONBytes)

	r := httptest.NewRequest(http.MethodPost, "/", reader)
	r.Header.Add("Content-Type", "application/json")
	w := httptest.NewRecorder()

	usersService.EXPECT().Login(gomock.Any(), request.Login, request.Password).Return(&model.LoginResult{
		User: model.User{
			Login: userLogin,
		},
		Token: jwtToken,
	}, nil)

	handler(w, r)

	require.Contains(t, w.Header().Get("Set-Cookie"), jwtToken, "response cookie is unset")
	require.Equal(t, http.StatusOK, w.Result().StatusCode)
}
