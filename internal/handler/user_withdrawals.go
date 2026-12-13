package handler

import (
	"encoding/json"
	"net/http"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/service"
)

// Получение информации о выводе средств
// Хендлер: GET /api/user/withdrawals.
// Хендлер доступен только авторизованному пользователю. Факты выводов в выдаче должны быть отсортированы по времени вывода от самых новых к самым старым. Формат даты — RFC3339.
// Формат запроса:
// GET /api/user/withdrawals HTTP/1.1
// Content-Length: 0
// Возможные коды ответа:
// 200 — успешная обработка запроса.
//   Формат ответа:
//   200 OK HTTP/1.1
//   Content-Type: application/json
//   ...

//   [
//       {
//           "order": "2377225624",
//           "sum": 500,
//           "processed_at": "2020-12-09T16:09:57+03:00"
//       }
//   ]

// 204 — нет ни одного списания.
// 401 — пользователь не авторизован.
// 500 — внутренняя ошибка сервера.

func BuildUserWithdrawalsHandler(withdrawalsService service.WithdrawalsService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		loginValue := r.Context().Value(model.UserLoginKey)

		if loginValue == nil {
			handleError(w, model.ErrInvalidLogin)
			return
		}

		login := loginValue.(string)
		withdrawals, err := withdrawalsService.GetUserWithdrawals(r.Context(), login)

		if err != nil {
			handleError(w, err)
			return
		}

		if len(*withdrawals) == 0 {
			w.WriteHeader(http.StatusNoContent)
			w.Write([]byte(http.StatusText(http.StatusNoContent)))
			return
		}

		res, err := json.Marshal(*withdrawals)

		if err != nil {
			handleError(w, err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write(res)
	}
}
