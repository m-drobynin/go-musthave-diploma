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
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestUserBalanceUnauthorized(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	withdrawalsService := mocks.NewMockWithdrawalsService(ctrl)
	handler := BuildUserBalanceHandler(withdrawalsService)

	r := httptest.NewRequest(http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Result().StatusCode)
}

func TestUserBalanceSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	withdrawalsService := mocks.NewMockWithdrawalsService(ctrl)
	handler := BuildUserBalanceHandler(withdrawalsService)

	ctx := context.WithValue(t.Context(), model.UserLoginKey, userLogin)

	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	mockBalance := model.UserBalance{
		WithdrawnPoints: decimal.NewFromInt(100),
		CurrentPoints:   decimal.NewFromInt(200),
	}

	withdrawalsService.EXPECT().GetUserBalance(gomock.Any(), userLogin).Return(&mockBalance, nil)

	handler(w, r)

	var balance model.UserBalance

	err := json.Unmarshal(w.Body.Bytes(), &balance)
	require.NoError(t, err)
	require.Equal(t, mockBalance, balance)
}
