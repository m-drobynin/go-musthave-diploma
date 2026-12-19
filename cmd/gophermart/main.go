package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/m-drobynin/go-musthave-diploma/internal/config"
	"github.com/m-drobynin/go-musthave-diploma/internal/handler"
	"github.com/m-drobynin/go-musthave-diploma/internal/logger"
	"github.com/m-drobynin/go-musthave-diploma/internal/middleware"
	"github.com/m-drobynin/go-musthave-diploma/internal/repository"
	"github.com/m-drobynin/go-musthave-diploma/internal/service"
	"github.com/m-drobynin/go-musthave-diploma/internal/storage"
	"github.com/shopspring/decimal"
)

var ErrJWTSecretEmpty = errors.New("no jwt secret token provided")

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	decimal.MarshalJSONWithoutQuotes = true

	config, err := config.GetAppConfig()

	if err != nil {
		return err
	}

	if config.JWTSecret == "" {
		return ErrJWTSecretEmpty
	}

	db, err := repository.PrepareDBConnection(config.DatabaseURI)

	if err != nil {
		return err
	}

	log, err := logger.NewLogger("info")

	if err != nil {
		return err
	}

	usersDB := storage.NewUsersDB(db)
	ordersDB := storage.NewOrdersDB(db)
	withdrawalsDB := storage.NewWithdrawalsDB(db)

	usersService := service.NewUsersServiceImpl(usersDB, config.JWTSecret)
	ordersService := service.NewOrdersServiceImpl(ordersDB, config.AccrualSystemAddress)
	withdrawalsService := service.NewWithdrawalsServiceImpl(withdrawalsDB, usersDB)

	worker := service.NewOrdersWorker(ordersService.ProcessPendingOrders)

	go worker.Run(context.Background())

	r := chi.NewRouter()

	r.Use(
		middleware.NewLoggerMiddleware(log),
		middleware.WithGzip,
		middleware.NewJwtAuthorizationMiddleware(usersService),
	)

	loginHandler := handler.BuildLoginUserHandler(usersService)
	registerHandler := handler.BuildRegisterUserHandler(usersService)
	balanceHandler := handler.BuildUserBalanceHandler(withdrawalsService)
	ordersHandler := handler.BuildUserOrdersHandler(ordersService)
	placeOrderHandler := handler.BuildPlaceOrderHandler(ordersService)
	withdrawalsHandler := handler.BuildUserWithdrawalsHandler(withdrawalsService)
	withdrawHandler := handler.BuildWithdrawBalanceHandler(withdrawalsService)

	r.Post("/api/user/login", loginHandler)
	r.Post("/api/user/orders", placeOrderHandler)
	r.Post("/api/user/register", registerHandler)
	r.Get("/api/user/balance", balanceHandler)
	r.Get("/api/user/orders", ordersHandler)
	r.Get("/api/user/withdrawals", withdrawalsHandler)
	r.Post("/api/user/balance/withdraw", withdrawHandler)

	return http.ListenAndServe(config.RunAddress, r)
}
