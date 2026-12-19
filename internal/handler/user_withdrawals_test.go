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

func TestUserWithdrawalsUnauthorized(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	withdrawalsService := mocks.NewMockWithdrawalsService(ctrl)
	handler := BuildUserWithdrawalsHandler(withdrawalsService)

	r := httptest.NewRequest(http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Result().StatusCode)
}

func TestUserWithdrawalsNoData(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	withdrawalsService := mocks.NewMockWithdrawalsService(ctrl)
	handler := BuildUserWithdrawalsHandler(withdrawalsService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	withdrawalsService.EXPECT().GetUserWithdrawals(gomock.Any(), userLogin).Return(&[]model.Withdrawal{}, nil)

	handler(w, r)

	require.Equal(t, http.StatusNoContent, w.Result().StatusCode)
}

func TestUserWithdrawalsSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	withdrawalsService := mocks.NewMockWithdrawalsService(ctrl)
	handler := BuildUserWithdrawalsHandler(withdrawalsService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	mockWithdrawals := []model.Withdrawal{
		{
			OrderNumber: "order_number",
			Login:       userLogin,
		},
	}

	withdrawalsService.EXPECT().GetUserWithdrawals(gomock.Any(), userLogin).Return(&mockWithdrawals, nil)

	handler(w, r)

	var withdrawals []model.Withdrawal

	err := json.Unmarshal(w.Body.Bytes(), &withdrawals)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, w.Result().StatusCode)
	require.Equal(t, mockWithdrawals[0].OrderNumber, withdrawals[0].OrderNumber)
}
