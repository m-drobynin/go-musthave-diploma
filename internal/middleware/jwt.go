package middleware

import (
	"context"
	"net/http"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/service"
)

func NewJwtAuthorizationMiddleware(usersService service.UsersService) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(NewJwtHandler(h, usersService))
	}
}

func NewJwtHandler(h http.Handler, usersService service.UsersService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("Authorization")

		if err != nil {
			h.ServeHTTP(w, r)
			return
		}

		user, err := usersService.AuthenticateUser(r.Context(), cookie.Value)

		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(http.StatusText(http.StatusUnauthorized)))
			return
		}

		ctx := context.WithValue(r.Context(), model.UserLoginKey, user.Login)
		h.ServeHTTP(w, r.WithContext(ctx))
	}
}
