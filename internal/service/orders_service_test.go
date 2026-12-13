package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

const newOrderNumber = "order_number_new"
const invaildOrderNumber = "order_number_invalid"
const processingOrderNumber = "order_number_processing"
const processedOrderNumber = "order_number_processed"
const userLogin = "user_login"

func TestOrdersServiceRegisterAlreadyRegisteredByOtherUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersDB := mocks.NewMockOrdersDBProvider(ctrl)
	ordersService := NewOrdersServiceImpl(ordersDB, "")

	ordersDB.EXPECT().Create(gomock.Any(), userLogin, newOrderNumber).Return(nil, model.ErrOrderAlreadyRegistered)
	ordersDB.EXPECT().GetOrder(gomock.Any(), newOrderNumber).Return(&model.Order{
		Login: "other_user",
	}, nil)

	err := ordersService.Register(t.Context(), userLogin, newOrderNumber)
	require.Equal(t, model.ErrOrderAlreadyRegisteredByOtherUser, err)
}

func TestOrdersServiceRegisterAlreadyRegistered(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersDB := mocks.NewMockOrdersDBProvider(ctrl)
	ordersService := NewOrdersServiceImpl(ordersDB, "")

	ordersDB.EXPECT().Create(gomock.Any(), userLogin, newOrderNumber).Return(nil, model.ErrOrderAlreadyRegistered)
	ordersDB.EXPECT().GetOrder(gomock.Any(), newOrderNumber).Return(&model.Order{
		Login: userLogin,
	}, nil)

	err := ordersService.Register(t.Context(), userLogin, newOrderNumber)
	require.Equal(t, model.ErrOrderAlreadyRegistered, err)
}

func TestOrdersServiceRegisterSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersDB := mocks.NewMockOrdersDBProvider(ctrl)
	ordersService := NewOrdersServiceImpl(ordersDB, "")

	ordersDB.EXPECT().Create(gomock.Any(), userLogin, newOrderNumber).Return(&model.Order{
		Number: newOrderNumber,
	}, nil)

	err := ordersService.Register(t.Context(), userLogin, newOrderNumber)
	require.NoError(t, err)
}

func TestOrdersServiceProcessPendingOrders(t *testing.T) {
	accrualMockResponses := map[string]AccrualResponse{
		newOrderNumber: {
			OrderNumber: newOrderNumber,
			Status:      model.AccrualStatusRegistered,
		},
		invaildOrderNumber: {
			OrderNumber: invaildOrderNumber,
			Status:      model.AccrualStatusInvalid,
		},
		processingOrderNumber: {
			OrderNumber: processingOrderNumber,
			Status:      model.AccrualStatusProcessing,
		},
		processedOrderNumber: {
			OrderNumber: processedOrderNumber,
			Status:      model.AccrualStatusProcessed,
			Accrual:     decimal.NewFromInt(100),
		},
	}
	ordersMock := []model.Order{
		{
			Number: newOrderNumber,
			Login:  userLogin,
		},
		{
			Number: invaildOrderNumber,
			Login:  userLogin,
		},
		{
			Number: processingOrderNumber,
			Login:  userLogin,
		},
		{
			Number: processedOrderNumber,
			Login:  userLogin,
		},
	}

	// accrual mock server
	accrualRouter := chi.NewRouter()
	accrualHandler := func(w http.ResponseWriter, r *http.Request) {
		var orderNumber = chi.URLParam(r, "orderNumber")
		order := accrualMockResponses[orderNumber]
		res, _ := json.Marshal(order)

		w.Header().Set("Content-Type", "application/json")
		w.Write(res)
	}
	accrualRouter.Get("/api/orders/{orderNumber}", accrualHandler)
	accrualServer := httptest.NewServer(accrualRouter)
	defer accrualServer.Close()

	// service init
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersDB := mocks.NewMockOrdersDBProvider(ctrl)
	ordersService := NewOrdersServiceImpl(ordersDB, accrualServer.URL)

	ordersDB.EXPECT().GetUnprocessedOrders(gomock.Any()).Return(&ordersMock, nil)
	ordersDB.EXPECT().UpdateOrder(gomock.Any(), newOrderNumber, userLogin, model.AccrualStatusRegistered, gomock.Any())
	ordersDB.EXPECT().UpdateOrder(gomock.Any(), invaildOrderNumber, userLogin, model.OrderStatusInvalid, gomock.Any())
	ordersDB.EXPECT().UpdateOrder(gomock.Any(), processingOrderNumber, userLogin, model.OrderStatusProcessing, gomock.Any())
	ordersDB.EXPECT().UpdateOrder(gomock.Any(), processedOrderNumber, userLogin, model.OrderStatusProcessed, gomock.Any())

	ordersService.ProcessPendingOrders(t.Context())
}

func TestGetGetUserOrders(t *testing.T) {
	// service init
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersDB := mocks.NewMockOrdersDBProvider(ctrl)
	ordersService := NewOrdersServiceImpl(ordersDB, "")

	ordersMock := []model.Order{
		{
			Number: newOrderNumber,
			Login:  userLogin,
		},
		{
			Number: processedOrderNumber,
			Login:  userLogin,
		},
	}

	ordersDB.EXPECT().GetUserOrders(gomock.Any(), userLogin).Return(&ordersMock, nil)

	res, err := ordersService.GetUserOrders(t.Context(), userLogin)

	require.NoError(t, err)
	require.Equal(t, res, &ordersMock)
}
