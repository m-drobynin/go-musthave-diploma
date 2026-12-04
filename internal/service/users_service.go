package service

import (
	"context"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/storage"
)

type UsersService interface {
	Register(ctx context.Context, login string, password string) (*model.LoginResult, error)
	Login(ctx context.Context, login string, password string) (*model.LoginResult, error)
	GetUser(ctx context.Context, login string) (*model.User, error)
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

func (service *UsersServiceImpl) Register(ctx context.Context, login string, password string) (*model.User, error) {
	return service.db.Create(ctx)
}

func (service *UsersServiceImpl) Login(ctx context.Context, login string, password string) (*model.User, error) {
	return service.db.Create(ctx)
}
