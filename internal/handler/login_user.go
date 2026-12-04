package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/m-drobynin/go-musthave-diploma/internal/service"
)

// Аутентификация пользователя
// Хендлер: POST /api/user/login.
// Аутентификация производится по паре логин/пароль.
// Для передачи аутентификационных данных используйте механизм cookies или HTTP-заголовок Authorization.
// Формат запроса:
// POST /api/user/login HTTP/1.1
// Content-Type: application/json
// ...

// {
//     "login": "<login>",
//     "password": "<password>"
// }
// Возможные коды ответа:
// 200 — пользователь успешно аутентифицирован;
// 400 — неверный формат запроса;
// 401 — неверная пара логин/пароль;
// 500 — внутренняя ошибка сервера.

func parseLoginReqestInfo(w http.ResponseWriter, r *http.Request) *LoginRequest {
	if r.Header.Get("Content-Type") != "application/json" {
		handleError(w, ErrBadRequest)
		return nil
	}

	bodyReader := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	body, err := io.ReadAll(bodyReader)

	if err != nil {
		handleError(w, fmt.Errorf("error while reading body: %v: %w", err, ErrInternal))
		return nil
	}

	if len(body) == 0 {
		handleError(w, fmt.Errorf("body is empty: %v: %w", err, ErrBadRequest))
		return nil
	}

	var request LoginRequest

	if err = json.Unmarshal(body, &request); err != nil {
		handleError(w, fmt.Errorf("error while unmarshalling: %v: %w", err, ErrInternal))
		return nil
	}

	return &request
}

func BuildLoginUserHandler(userService service.UsersService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		request := parseLoginReqestInfo(w, r)
		loginResult, err := userService.Login(r.Context(), request.Login, request.Password)

		if err != nil {
			handleError(w, err)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "Authorization",
			Value:    loginResult.Token,
			Path:     "/",
			HttpOnly: true,
		})
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(http.StatusText(http.StatusOK)))
	}
}
