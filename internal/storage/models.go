package storage

import (
	"context"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
)

type UsersDBProvider interface {
	Create(ctx context.Context) (*model.User, error)
	GetByID(ctx context.Context, userID string) (*model.User, error)
}
