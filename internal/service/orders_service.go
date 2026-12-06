package service

import (
	"context"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/storage"
)

type OrdersService interface {
	Register(ctx context.Context, login string, orderNumber string) error
	GetUserOrders(ctx context.Context, login string) (*[]model.Order, error)
}

type OrdersServiceImpl struct {
	db storage.OrdersDBProvider
}

func NewOrdersServiceImpl(db storage.OrdersDBProvider) *OrdersServiceImpl {
	service := &OrdersServiceImpl{
		db: db,
	}

	return service
}

func (service *OrdersServiceImpl) Register(ctx context.Context, login string, orderNumber string) error {
	order, err := service.db.Create(ctx, login, orderNumber)

	if order != nil {
		// process
	}

	return err
}

func (service *OrdersServiceImpl) GetUserOrders(ctx context.Context, login string) (*[]model.Order, error) {
	return service.db.GetUserOrders(ctx, login)
}
