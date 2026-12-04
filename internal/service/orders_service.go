package service

import (
	"context"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
)

type OrdersService interface {
	Register(ctx context.Context, login string, orderNumber string) error
	GetUserOrders(ctx context.Context, login string) (*[]model.Order, error)
}
