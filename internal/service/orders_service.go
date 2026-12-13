package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/storage"
	"github.com/shopspring/decimal"
)

type OrdersService interface {
	Register(ctx context.Context, login string, orderNumber string) error
	GetUserOrders(ctx context.Context, login string) (*[]model.Order, error)
}

type OrdersServiceImpl struct {
	ordersDB       storage.OrdersDBProvider
	accrualAddress string
	client         http.Client
}

type AccrualResponse struct {
	OrderNumber string          `json:"order"`
	Status      string          `json:"status"`
	Accrual     decimal.Decimal `json:"accrual"`
}

func NewOrdersServiceImpl(ordersDB storage.OrdersDBProvider, accrualAddress string) *OrdersServiceImpl {
	service := &OrdersServiceImpl{
		ordersDB:       ordersDB,
		accrualAddress: accrualAddress,
		client: http.Client{
			Timeout: 2 * time.Second,
		},
	}

	return service
}

func (service *OrdersServiceImpl) Register(ctx context.Context, login string, orderNumber string) error {
	_, err := service.ordersDB.Create(ctx, login, orderNumber)

	if err != nil {
		if errors.Is(err, model.ErrOrderAlreadyRegistered) {
			existingOrder, err := service.ordersDB.GetOrder(ctx, orderNumber)

			if err != nil {
				return err
			}

			if existingOrder.Login == login {
				return model.ErrOrderAlreadyRegistered
			} else {
				return model.ErrOrderAlreadyRegisteredByOtherUser
			}
		}

		return err
	}

	return nil
}

func (service *OrdersServiceImpl) GetUserOrders(ctx context.Context, login string) (*[]model.Order, error) {
	return service.ordersDB.GetUserOrders(ctx, login)
}

func (service *OrdersServiceImpl) RunProcessOrdersWorker(ctx context.Context) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			nextInterval := time.Second
			err := service.ProcessPendingOrders(ctx)

			if err != nil {
				log.Printf("error while processing orders batch: %v", err)

				if errors.Is(err, model.ErrTooManyRequests) {
					nextInterval = time.Minute
				}
			}

			timer.Reset(nextInterval)
		}
	}
}

func (service *OrdersServiceImpl) ProcessPendingOrders(ctx context.Context) error {
	unprocessedOrders, err := service.ordersDB.GetUnprocessedOrders(ctx)

	if err != nil {
		return err
	}

	for _, order := range *unprocessedOrders {
		err = service.processOrder(ctx, order)

		if err != nil {
			log.Printf("error while processing order %v: %v", order.Number, err)

			if errors.Is(err, model.ErrTooManyRequests) {
				return err
			}
		}
	}

	return nil
}

func (service *OrdersServiceImpl) processOrder(ctx context.Context, order model.Order) error {
	req, err := http.NewRequestWithContext(ctx, "GET", service.accrualAddress+`/api/orders/`+order.Number, nil)

	if err != nil {
		return err
	}

	resp, err := service.client.Do(req)

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusTooManyRequests:
		return model.ErrTooManyRequests
	case http.StatusNoContent:
		return nil
	case http.StatusOK:
		body, err := io.ReadAll(resp.Body)

		if err != nil {
			return err
		}

		var response AccrualResponse

		if err = json.Unmarshal(body, &response); err != nil {
			return err
		}

		err = service.ordersDB.UpdateOrder(ctx, order.Number, order.Login, response.Status, response.Accrual)

		if err != nil {
			return err
		}

		return nil
	default:
		return model.ErrUnexpectedError
	}
}
