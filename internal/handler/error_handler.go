package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
)

func handleError(w http.ResponseWriter, err error) {
	log.Printf("Error occured: %v", err)

	if errors.Is(err, model.ErrDBNotFound) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(http.StatusText(http.StatusNotFound)))
		return
	}

	if errors.Is(err, model.ErrDBDeleted) {
		w.WriteHeader(http.StatusGone)
		w.Write([]byte(http.StatusText(http.StatusGone)))
		return
	}

	if errors.Is(err, model.ErrInvalidLogin) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(http.StatusText(http.StatusUnauthorized)))
		return
	}

	if errors.Is(err, model.ErrLoginAlreadyTaken) || errors.Is(err, model.ErrWithdrawalConflict) {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(http.StatusText(http.StatusConflict)))
		return
	}

	if errors.Is(err, ErrBadRequest) || errors.Is(err, model.ErrIncorrectLogin) ||
		errors.Is(err, model.ErrIncorrectSum) || errors.Is(err, model.ErrNotUpdated) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(http.StatusText(http.StatusBadRequest)))
		return
	}

	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte(http.StatusText(http.StatusInternalServerError)))
}
