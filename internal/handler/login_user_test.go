package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
	"github.com/stretchr/testify/require"
)

func TestLoginUserBadRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersService := mocks.NewMockUsersService(ctrl)
	handler := BuildLoginUserHandler(usersService)

	r := httptest.NewRequest(http.MethodPost, "/", nil)
	w := httptest.NewRecorder()

	handler(w, r)

	require.Equal(t, http.StatusBadRequest, w.Result().StatusCode)

	// reqJSONBytes, _ := json.Marshal(codes)
	// reader := bytes.NewReader(reqJSONBytes)

	// ctx := context.WithValue(t.Context(), model.UserIDKey, userID)
	// r := httptest.NewRequestWithContext(ctx, http.MethodDelete, config.GetBaseURL(), reader)
	// r.Header.Add("Content-Type", jsonContentType)
	// w := httptest.NewRecorder()

	// service.EXPECT().DeleteBatch(gomock.Any(), codes, userID).Return(nil)

	// handler(w, r)

	// assert.Equal(t, http.StatusAccepted, w.Code, "Код ответа не совпадает с ожидаемым")
}

func TestLoginUserUnauthorized(t *testing.T) {

}

func TestLoginUserSuccess(t *testing.T) {

}
