package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/storage"
)

type OrdersService interface {
	Register(ctx context.Context, login string, orderNumber string) error
	GetUserOrders(ctx context.Context, login string) (*[]model.Order, error)
}

type OrderJob struct {
	Login       string
	OrderNumber string
}

type OrdersServiceImpl struct {
	mu               sync.Mutex
	ordersDB         storage.OrdersDBProvider
	usersDB          storage.UsersDBProvider
	accuralAddress   string
	currentOrders    []OrderJob
	processingOrders chan []OrderJob
}

type AccuralResponse struct {
	OrderNumber string  `json:"order"`
	Status      string  `json:"status"`
	Accural     float64 `json:"accural"`
}

func NewOrdersServiceImpl(ordersDB storage.OrdersDBProvider, usersDB storage.UsersDBProvider, accuralAddress string) *OrdersServiceImpl {
	service := &OrdersServiceImpl{
		ordersDB:         ordersDB,
		usersDB:          usersDB,
		accuralAddress:   accuralAddress,
		currentOrders:    []OrderJob{},
		processingOrders: make(chan []OrderJob, 100),
	}

	return service
}

func (service *OrdersServiceImpl) Register(ctx context.Context, login string, orderNumber string) error {
	order, err := service.ordersDB.Create(ctx, login, orderNumber)

	if err != nil {
		return err
	}

	service.addCurrentOrder(order.Login, order.Number)

	return nil
}

func (service *OrdersServiceImpl) GetUserOrders(ctx context.Context, login string) (*[]model.Order, error) {
	return service.ordersDB.GetUserOrders(ctx, login)
}

func (service *OrdersServiceImpl) RunProcessOrdersWorker(ctx context.Context) {
	go service.startOrdersWorker(ctx)
	go service.startScheduler(ctx)
}

func (service *OrdersServiceImpl) startScheduler(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.mu.Lock()

			batch := service.currentOrders
			service.processingOrders <- batch
			service.currentOrders = []OrderJob{}

			service.mu.Unlock()
		}
	}
}

func (service *OrdersServiceImpl) startOrdersWorker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case orderJobs, ok := <-service.processingOrders:
			if !ok {
				return
			}

			for _, order := range orderJobs {
				accRes, err := service.processOrder(ctx, order)

				if err != nil || (accRes != nil && accRes.Status == model.OrderStatusNew || accRes.Status == model.OrderStatusProcessing) {
					service.addCurrentOrder(order.Login, order.OrderNumber)
				}
			}
		}
	}
}

func (service *OrdersServiceImpl) addCurrentOrder(login string, number string) {
	service.mu.Lock()
	service.currentOrders = append(service.currentOrders, OrderJob{
		Login:       login,
		OrderNumber: number,
	})
	service.mu.Unlock()
}

func (service *OrdersServiceImpl) processOrder(ctx context.Context, order OrderJob) (*AccuralResponse, error) {
	resp, err := http.Get(service.accuralAddress + `/api/orders/` + order.OrderNumber)

	if err != nil {
		return nil, err
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, err
	}

	var response AccuralResponse

	if err = json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	err = service.ordersDB.UpdateOrder(ctx, order.OrderNumber, response.Status, response.Accural)

	if err != nil {
		return nil, err
	}

	if response.Status == model.OrderStatusProcessed && response.Accural != 0 {
		err = service.usersDB.AddPoints(ctx, order.Login, response.Accural)

		if err != nil {
			return nil, err
		}
	}

	return &response, nil
}
