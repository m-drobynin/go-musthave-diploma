package service

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
)

type OrdersWorker struct {
	process func(ctx context.Context) error
}

func NewOrdersWorker(process func(ctx context.Context) error) OrdersWorker {
	return OrdersWorker{
		process: process,
	}
}

func (worker *OrdersWorker) Run(ctx context.Context) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			nextInterval := time.Second
			err := worker.process(ctx)

			if err != nil {
				log.Printf("error while processing: %v", err)

				if errors.Is(err, model.ErrTooManyRequests) {
					nextInterval = time.Minute
				}
			}

			timer.Reset(nextInterval)
		}
	}
}
