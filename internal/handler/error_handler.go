package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/service"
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

	if errors.Is(err, service.ErrInvalidLogin) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(http.StatusText(http.StatusUnauthorized)))
		return
	}

	if errors.Is(err, service.ErrLoginAlreadyTaken) {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(http.StatusText(http.StatusConflict)))
		return
	}

	if errors.Is(err, ErrInternal) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(http.StatusText(http.StatusInternalServerError)))
		return
	}

	w.WriteHeader(http.StatusBadRequest)
	w.Write([]byte(http.StatusText(http.StatusBadRequest)))
}
