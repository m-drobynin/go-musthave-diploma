package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/mocks"
)

const newOrderNumber = "order_number_new"
const invaildOrderNumber = "order_number_invalid"
const processingOrderNumber = "order_number_processing"
const processedOrderNumber = "order_number_processed"
const userLogin = "user_login"

func TestOrdersService(t *testing.T) {
	accuralMockResponses := map[string]AccuralResponse{
		newOrderNumber: {
			OrderNumber: newOrderNumber,
			Status:      model.OrderStatusNew,
		},
		invaildOrderNumber: {
			OrderNumber: invaildOrderNumber,
			Status:      model.OrderStatusInvalid,
		},
		processingOrderNumber: {
			OrderNumber: processingOrderNumber,
			Status:      model.OrderStatusProcessing,
		},
		processedOrderNumber: {
			OrderNumber: processedOrderNumber,
			Status:      model.OrderStatusProcessed,
			Accural:     100,
		},
	}

	// accural mock server
	accuralRouter := chi.NewRouter()
	accuralHandler := func(w http.ResponseWriter, r *http.Request) {
		var orderNumber = chi.URLParam(r, "orderNumber")
		order := accuralMockResponses[orderNumber]
		res, _ := json.Marshal(order)

		w.Header().Set("Content-Type", "application/json")
		w.Write(res)
	}
	accuralRouter.Get("/api/orders/{orderNumber}", accuralHandler)
	accuralServer := httptest.NewServer(accuralRouter)
	defer accuralServer.Close()

	// service init
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	ordersDB := mocks.NewMockOrdersDBProvider(ctrl)
	usersDB := mocks.NewMockUsersDBProvider(ctrl)
	ordersService := NewOrdersServiceImpl(ordersDB, usersDB, accuralServer.URL)

	ctx, cancelCtx := context.WithCancel(t.Context())

	go ordersService.RunProcessOrdersWorker(ctx)

	ordersDB.EXPECT().Create(gomock.Any(), userLogin, newOrderNumber).Return(&model.Order{
		Login:  userLogin,
		Number: newOrderNumber,
	}, nil)
	ordersDB.EXPECT().Create(gomock.Any(), userLogin, invaildOrderNumber).Return(&model.Order{
		Login:  userLogin,
		Number: invaildOrderNumber,
	}, nil)
	// ordersDB.EXPECT().Create(gomock.Any(), userLogin, processingOrderNumber).Return(&model.Order{
	// 	Login:  userLogin,
	// 	Number: processingOrderNumber,
	// }, nil)
	// ordersDB.EXPECT().Create(gomock.Any(), userLogin, processedOrderNumber).Return(&model.Order{
	// 	Login:  userLogin,
	// 	Number: processedOrderNumber,
	// }, nil)

	// processing
	ordersDB.EXPECT().UpdateOrder(gomock.Any(), newOrderNumber, model.OrderStatusNew, gomock.Any()).Do(func(context.Context, string, string, float64) {
		accuralMockResponses[newOrderNumber] = AccuralResponse{
			OrderNumber: newOrderNumber,
			Status:      model.OrderStatusProcessed,
			Accural:     100,
		}
	})
	ordersDB.EXPECT().UpdateOrder(gomock.Any(), invaildOrderNumber, model.OrderStatusInvalid, gomock.Any())

	ordersService.Register(t.Context(), userLogin, newOrderNumber)
	ordersService.Register(t.Context(), userLogin, invaildOrderNumber)

	time.Sleep(250 * time.Millisecond)

	ordersDB.EXPECT().UpdateOrder(gomock.Any(), newOrderNumber, model.OrderStatusProcessed, gomock.Any())

	// ordersDB.EXPECT().UpdateOrder(gomock.Any(), newOrderNumber, model.OrderStatusNew, gomock.Any())
	// ordersDB.EXPECT().UpdateOrder(gomock.Any(), processingOrderNumber, model.OrderStatusProcessing, gomock.Any())
	// ordersDB.EXPECT().UpdateOrder(gomock.Any(), processedOrderNumber, model.OrderStatusProcessed, gomock.Any())
	// usersDB.EXPECT().AddPoints(gomock.Any(), userLogin, float64(100)).MinTimes(2)

	// ordersService.Register(t.Context(), userLogin, processingOrderNumber)
	// ordersService.Register(t.Context(), userLogin, processedOrderNumber)

	time.Sleep(200 * time.Millisecond)
	cancelCtx()
}
