package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
	"github.com/stretchr/testify/require"
	"resty.dev/v3"
)

func TestJwtAuthorizationMiddlewareNoCookie(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	userService := mocks.NewMockUsersService(ctrl)

	var ctxRes interface{}

	mockHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctxRes = r.Context().Value(model.UserLoginKey)
	})

	mw := NewJwtAuthorizationMiddleware(userService)

	r := chi.NewRouter()
	r.Use(mw)
	r.Get("/", mockHandler)

	ts := httptest.NewServer(r)
	defer ts.Close()

	resp, err := http.Get(ts.URL)

	require.NoError(t, err, "error making HTTP request")
	require.Equal(t, nil, ctxRes)
	resp.Body.Close()
}

func TestJwtAuthorizationMiddlewareInvalidCookie(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	userService := mocks.NewMockUsersService(ctrl)

	var ctxRes interface{}

	mockHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctxRes = r.Context().Value(model.UserLoginKey)
	})

	mw := NewJwtAuthorizationMiddleware(userService)

	r := chi.NewRouter()
	r.Use(mw)
	r.Get("/", mockHandler)

	ts := httptest.NewServer(r)
	defer ts.Close()

	jwtToken := "jwt_token"

	req := resty.New().R()
	req.Method = "GET"
	req.URL = ts.URL
	req.Cookies = []*http.Cookie{
		{
			Name:  "Authorization",
			Value: jwtToken,
		},
	}

	userService.EXPECT().AuthenticateUser(gomock.Any(), jwtToken).Return(nil, errors.New("error"))

	resp, err := req.Send()
	require.NoError(t, err, "error making HTTP request")
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode())
	require.Equal(t, nil, ctxRes)
	resp.Body.Close()
}

func TestJwtAuthorizationMiddlewareSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	userService := mocks.NewMockUsersService(ctrl)

	var ctxRes interface{}

	mockHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctxRes = r.Context().Value(model.UserLoginKey)
	})

	mw := NewJwtAuthorizationMiddleware(userService)

	r := chi.NewRouter()
	r.Use(mw)
	r.Get("/", mockHandler)

	ts := httptest.NewServer(r)
	defer ts.Close()

	jwtToken := "jwt_token"
	userLogin := "user_login"

	req := resty.New().R()
	req.Method = "GET"
	req.URL = ts.URL
	req.Cookies = []*http.Cookie{
		{
			Name:  "Authorization",
			Value: jwtToken,
		},
	}

	userService.EXPECT().AuthenticateUser(gomock.Any(), jwtToken).Return(&model.User{
		Login: userLogin,
	}, nil)

	resp, err := req.Send()
	require.NoError(t, err, "error making HTTP request")
	require.Equal(t, userLogin, ctxRes)
	resp.Body.Close()
}
