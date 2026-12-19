package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
	"github.com/stretchr/testify/require"
)

func TestUserOrdersUnauthorized(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersService := mocks.NewMockOrdersService(ctrl)
	handler := BuildUserOrdersHandler(ordersService)

	r := httptest.NewRequest(http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Result().StatusCode)
}

func TestUserOrdersNoData(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersService := mocks.NewMockOrdersService(ctrl)
	handler := BuildUserOrdersHandler(ordersService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	ordersService.EXPECT().GetUserOrders(gomock.Any(), userLogin).Return(&[]model.Order{}, nil)

	handler(w, r)

	require.Equal(t, http.StatusNoContent, w.Result().StatusCode)
}

func TestUserOrdersSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersService := mocks.NewMockOrdersService(ctrl)
	handler := BuildUserOrdersHandler(ordersService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	mockOrders := []model.Order{
		{
			Number: "order_number",
			Login:  userLogin,
		},
	}

	ordersService.EXPECT().GetUserOrders(gomock.Any(), userLogin).Return(&mockOrders, nil)

	handler(w, r)

	var orders []model.Order

	err := json.Unmarshal(w.Body.Bytes(), &orders)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, w.Result().StatusCode)
	require.Equal(t, mockOrders[0].Number, orders[0].Number)
}
