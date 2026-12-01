package service

import (
	"context"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/storage"
)

type UsersService interface {
	Create(ctx context.Context) (*model.User, error)
	GetByID(ctx context.Context, userID string) (*model.User, error)
}

type UsersServiceImpl struct {
	db storage.UsersDBProvider
}

func NewUsersServiceImpl(db storage.UsersDBProvider) *UsersServiceImpl {
	service := &UsersServiceImpl{
		db: db,
	}

	return service
}

func (service *UsersServiceImpl) Create(ctx context.Context) (*model.User, error) {
	return service.db.Create(ctx)
}

func (service *UsersServiceImpl) GetByID(ctx context.Context, userID string) (*model.User, error) {
	return service.db.GetByID(ctx, userID)
}
