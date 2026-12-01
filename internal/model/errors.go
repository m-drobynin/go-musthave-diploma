package model

import "errors"

var ErrDBNotFound = errors.New("not found")
var ErrDBDeleted = errors.New("deleted")
