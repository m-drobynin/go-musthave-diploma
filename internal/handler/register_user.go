package handler

import (
	"net/http"

	"github.com/m-drobynin/go-musthave-diploma/internal/service"
)

// Регистрация пользователя
// Хендлер: POST /api/user/register.
// Регистрация производится по паре логин/пароль. Каждый логин должен быть уникальным.
// После успешной регистрации должна происходить автоматическая аутентификация пользователя.
// Для передачи аутентификационных данных используйте механизм cookies или HTTP-заголовок Authorization.
// Формат запроса:
// POST /api/user/register HTTP/1.1
// Content-Type: application/json
// ...

// {
//     "login": "<login>",
//     "password": "<password>"
// }
// Возможные коды ответа:
// 200 — пользователь успешно зарегистрирован и аутентифицирован;
// 400 — неверный формат запроса;
// 409 — логин уже занят;
// 500 — внутренняя ошибка сервера.

func BuildRegisterUserHandler(userService service.UsersService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		request, err := parseLoginReqestInfo(w, r)

		if err != nil {
			handleError(w, err)
			return
		}

		loginResult, err := userService.Register(r.Context(), request.Login, request.Password)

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
