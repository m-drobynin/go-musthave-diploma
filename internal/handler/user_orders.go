package handler

import (
	"encoding/json"
	"net/http"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/service"
)

// Получение списка загруженных номеров заказов
// Хендлер: GET /api/user/orders.
// Хендлер доступен только авторизованному пользователю. Номера заказа в выдаче должны быть отсортированы по времени загрузки от самых новых к самым старым. Формат даты — RFC3339.
// Доступные статусы обработки расчётов:
// NEW — заказ загружен в систему, но не попал в обработку;
// PROCESSING — вознаграждение за заказ рассчитывается;
// INVALID — система расчёта вознаграждений отказала в расчёте;
// PROCESSED — данные по заказу проверены и информация о расчёте успешно получена.
// Формат запроса:
// GET /api/user/orders HTTP/1.1
// Content-Length: 0
// Возможные коды ответа:
// 200 — успешная обработка запроса.
//   Формат ответа:
//   200 OK HTTP/1.1
//   Content-Type: application/json
//   ...

//   [
//       {
//           "number": "9278923470",
//           "status": "PROCESSED",
//           "accrual": 500,
//           "uploaded_at": "2020-12-10T15:15:45+03:00"
//       },
//       {
//           "number": "12345678903",
//           "status": "PROCESSING",
//           "uploaded_at": "2020-12-10T15:12:01+03:00"
//       },
//       {
//           "number": "346436439",
//           "status": "INVALID",
//           "uploaded_at": "2020-12-09T16:09:53+03:00"
//       }
//   ]

// 204 — нет данных для ответа.
// 401 — пользователь не авторизован.
// 500 — внутренняя ошибка сервера.

func BuildUserOrdersHandler(ordersService service.OrdersService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		loginValue := r.Context().Value(model.UserLoginKey)

		if loginValue == nil {
			handleError(w, model.ErrInvalidLogin)
			return
		}

		login := loginValue.(string)
		orders, err := ordersService.GetUserOrders(r.Context(), login)

		if err != nil {
			handleError(w, err)
			return
		}

		if len(*orders) == 0 {
			w.WriteHeader(http.StatusNoContent)
			w.Write([]byte(http.StatusText(http.StatusNoContent)))
			return
		}

		res, err := json.Marshal(*orders)

		if err != nil {
			handleError(w, err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write(res)
	}
}
