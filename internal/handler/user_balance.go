package handler

import (
	"encoding/json"
	"net/http"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/service"
)

// Получение текущего баланса пользователя
// Хендлер: GET /api/user/balance.
// Хендлер доступен только авторизованному пользователю. В ответе должны содержаться данные о текущей сумме баллов лояльности, а также сумме использованных за весь период регистрации баллов.
// Формат запроса:
// GET /api/user/balance HTTP/1.1
// Content-Length: 0
// Возможные коды ответа:
// 200 — успешная обработка запроса.
//   Формат ответа:
//   200 OK HTTP/1.1
//   Content-Type: application/json
//   ...

//   {
//       "current": 500.5,
//       "withdrawn": 42
//   }

// 401 — пользователь не авторизован.
// 500 — внутренняя ошибка сервера.

func BuildUserBalanceHandler(userService service.UsersService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		login := r.Context().Value(model.UserLoginKey).(string)
		user, err := userService.GetUser(r.Context(), login)

		if err != nil {
			handleError(w, err)
			return
		}

		response := BalanceResponse{
			Current:   user.CurrentPoints,
			Withdrawn: user.WithdrawnPoints,
		}

		res, err := json.Marshal(response)

		if err != nil {
			handleError(w, err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write(res)
	}
}
