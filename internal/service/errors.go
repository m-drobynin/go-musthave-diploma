package service

import "errors"

var ErrInvalidLogin = errors.New("invalid login or password")
var ErrLoginAlreadyTaken = errors.New("login is taken already")

var ErrOrderAlreadyRegistered = errors.New("order already registered")
var ErrOrderAlreadyRegisteredByOtherUser = errors.New("order already registered by other user")

var ErrInsufficientBalance = errors.New("insufficient balance")
