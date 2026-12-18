package service

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/stretchr/testify/require"
)

func TestOrderWorkerCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		var calls atomic.Int32

		worker := NewOrdersWorker(func(ctx context.Context) error {
			calls.Add(1)
			return nil
		})

		go worker.Run(ctx)
		synctest.Wait()

		time.Sleep(10 * time.Second)
		synctest.Wait()

		require.Equal(t, int32(10), calls.Load())
	})
}

func TestOrderWorkerTooManyRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		var calls atomic.Int32

		worker := NewOrdersWorker(func(ctx context.Context) error {
			calls.Add(1)
			return model.ErrTooManyRequests
		})

		go worker.Run(ctx)
		synctest.Wait()

		time.Sleep(time.Second)
		synctest.Wait()

		require.Equal(t, int32(1), calls.Load())

		time.Sleep(time.Minute - time.Nanosecond)
		synctest.Wait()

		require.Equal(t, int32(1), calls.Load())

		time.Sleep(time.Nanosecond)
		synctest.Wait()

		require.Equal(t, int32(2), calls.Load())
	})
}

func TestOrderWorkerCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		done := make(chan struct{})

		worker := NewOrdersWorker(func(ctx context.Context) error {
			return model.ErrTooManyRequests
		})

		go func() {
			defer close(done)
			worker.Run(ctx)
		}()

		synctest.Wait()

		time.Sleep(time.Second)
		synctest.Wait()

		cancel()
		synctest.Wait()

		select {
		case <-done:
			// Worker завершился.
		default:
			t.Fatal("worker did not stop after cancellation")
		}
	})
}
