package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
	"github.com/stretchr/testify/require"
)

func TestPlaceOrderUnauthorized(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersService := mocks.NewMockOrdersService(ctrl)
	handler := BuildPlaceOrderHandler(ordersService)

	r := httptest.NewRequest(http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Result().StatusCode)
}

func TestPlaceOrderBadRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersService := mocks.NewMockOrdersService(ctrl)
	handler := BuildPlaceOrderHandler(ordersService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusBadRequest, w.Result().StatusCode)
}

func TestPlaceOrderIncorrectOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersService := mocks.NewMockOrdersService(ctrl)
	handler := BuildPlaceOrderHandler(ordersService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	reader := bytes.NewReader([]byte("order_number"))

	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", reader)
	r.Header.Add("Content-Type", "text/plain")
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusUnprocessableEntity, w.Result().StatusCode)
}

func TestPlaceOrderConflict(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersService := mocks.NewMockOrdersService(ctrl)
	handler := BuildPlaceOrderHandler(ordersService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	orderNumber := "12345678903"
	reader := bytes.NewReader([]byte(orderNumber))

	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", reader)
	r.Header.Add("Content-Type", "text/plain")
	w := httptest.NewRecorder()

	ordersService.EXPECT().Register(gomock.Any(), userLogin, orderNumber).Return(model.ErrOrderAlreadyRegisteredByOtherUser)

	handler(w, r)

	require.Equal(t, http.StatusConflict, w.Result().StatusCode)
}

func TestPlaceOrderAccepted(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersService := mocks.NewMockOrdersService(ctrl)
	handler := BuildPlaceOrderHandler(ordersService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	orderNumber := "12345678903"
	reader := bytes.NewReader([]byte(orderNumber))

	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", reader)
	r.Header.Add("Content-Type", "text/plain")
	w := httptest.NewRecorder()

	ordersService.EXPECT().Register(gomock.Any(), userLogin, orderNumber).Return(nil)

	handler(w, r)

	require.Equal(t, http.StatusAccepted, w.Result().StatusCode)
}

func TestPlaceOrderSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersService := mocks.NewMockOrdersService(ctrl)
	handler := BuildPlaceOrderHandler(ordersService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	orderNumber := "12345678903"
	reader := bytes.NewReader([]byte(orderNumber))

	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", reader)
	r.Header.Add("Content-Type", "text/plain")
	w := httptest.NewRecorder()

	ordersService.EXPECT().Register(gomock.Any(), userLogin, orderNumber).Return(model.ErrOrderAlreadyRegistered)

	handler(w, r)

	require.Equal(t, http.StatusOK, w.Result().StatusCode)
}
