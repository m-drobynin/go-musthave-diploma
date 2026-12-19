package model

import "errors"

var ErrDBNotFound = errors.New("not found")
var ErrDBDeleted = errors.New("deleted")
var ErrNotUpdated = errors.New("no updates")

var ErrInvalidJWT = errors.New("invalid jwt")
var ErrUnexpectedSigning = errors.New("unexpected signing")
var ErrUnauthorized = errors.New("unauthorized")

var ErrIncorrectLogin = errors.New("login or password empty or incorrect")
var ErrInvalidLogin = errors.New("invalid login or password")
var ErrLoginAlreadyTaken = errors.New("login is taken already")

var ErrOrderAlreadyRegistered = errors.New("order already registered")
var ErrOrderAlreadyRegisteredByOtherUser = errors.New("order already registered by other user")

var ErrInsufficientBalance = errors.New("insufficient balance")
var ErrIncorrectSum = errors.New("incorrect sum")

var ErrTooManyRequests = errors.New("too many requests")
var ErrUnexpectedError = errors.New("unexpected error")

var ErrWithdrawalAlreadyExists = errors.New("withdrawal already exists")
var ErrWithdrawalConflict = errors.New("withdrawal conflict")
