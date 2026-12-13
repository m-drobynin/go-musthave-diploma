package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestWithdrawBalanceHandlerUnauthorized(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	withdrawalsService := mocks.NewMockWithdrawalsService(ctrl)
	handler := BuildWithdrawBalanceHandler(withdrawalsService)

	r := httptest.NewRequest(http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Result().StatusCode)
}

func TestWithdrawBalanceHandlerBadRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	withdrawalsService := mocks.NewMockWithdrawalsService(ctrl)
	handler := BuildWithdrawBalanceHandler(withdrawalsService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusBadRequest, w.Result().StatusCode)
}

func TestWithdrawBalanceHandlerInvalidNumber(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	withdrawalsService := mocks.NewMockWithdrawalsService(ctrl)
	handler := BuildWithdrawBalanceHandler(withdrawalsService)

	request := WithdrawRequest{
		Order: "order_number",
	}
	reqJSONBytes, err := json.Marshal(request)
	require.NoError(t, err)
	reader := bytes.NewReader(reqJSONBytes)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", reader)
	r.Header.Add("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusUnprocessableEntity, w.Result().StatusCode)
}

func TestWithdrawBalanceHandlerInsufficientBalance(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	withdrawalsService := mocks.NewMockWithdrawalsService(ctrl)
	handler := BuildWithdrawBalanceHandler(withdrawalsService)

	request := WithdrawRequest{
		Order: "12345678903",
		Sum:   decimal.NewFromInt(100500),
	}
	reqJSONBytes, err := json.Marshal(request)
	require.NoError(t, err)
	reader := bytes.NewReader(reqJSONBytes)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", reader)
	r.Header.Add("Content-Type", "application/json")
	w := httptest.NewRecorder()

	withdrawalsService.EXPECT().Withdraw(gomock.Any(), userLogin, request.Order, request.Sum).Return(model.ErrInsufficientBalance)

	handler(w, r)

	require.Equal(t, http.StatusPaymentRequired, w.Result().StatusCode)
}

func TestWithdrawBalanceHandlerSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	withdrawalsService := mocks.NewMockWithdrawalsService(ctrl)
	handler := BuildWithdrawBalanceHandler(withdrawalsService)

	request := WithdrawRequest{
		Order: "12345678903",
		Sum:   decimal.NewFromInt(100500),
	}
	reqJSONBytes, err := json.Marshal(request)
	require.NoError(t, err)
	reader := bytes.NewReader(reqJSONBytes)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", reader)
	r.Header.Add("Content-Type", "application/json")
	w := httptest.NewRecorder()

	withdrawalsService.EXPECT().Withdraw(gomock.Any(), userLogin, request.Order, request.Sum).Return(nil)

	handler(w, r)

	require.Equal(t, http.StatusOK, w.Result().StatusCode)
}
