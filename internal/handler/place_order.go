package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/service"
	"github.com/m-drobynin/go-musthave-diploma/internal/utils"
)

// Загрузка номера заказа
// Хендлер: POST /api/user/orders.
// Хендлер доступен только аутентифицированным пользователям. Номером заказа является последовательность цифр произвольной длины.
// Номер заказа может быть проверен на корректность ввода с помощью алгоритма Луна.
// Формат запроса:
// POST /api/user/orders HTTP/1.1
// Content-Type: text/plain
// ...

// 12345678903
// Возможные коды ответа:
// 200 — номер заказа уже был загружен этим пользователем;
// 202 — новый номер заказа принят в обработку;
// 400 — неверный формат запроса;
// 401 — пользователь не аутентифицирован;
// 409 — номер заказа уже был загружен другим пользователем;
// 422 — неверный формат номера заказа;
// 500 — внутренняя ошибка сервера.

func BuildPlaceOrderHandler(ordersService service.OrdersService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		loginValue := r.Context().Value(model.UserLoginKey)

		if loginValue == nil {
			handleError(w, model.ErrInvalidLogin)
			return
		}

		login := loginValue.(string)

		if r.Header.Get("Content-Type") != "text/plain" {
			handleError(w, ErrBadRequest)
			return
		}

		bodyReader := http.MaxBytesReader(w, r.Body, maxBodyBytes)
		body, err := io.ReadAll(bodyReader)

		if err != nil {
			var maxBytesErr *http.MaxBytesError

			if errors.As(err, &maxBytesErr) {
				handleError(w, fmt.Errorf("body is too long: %v: %w", err, ErrBadRequest))
				return
			}

			handleError(w, fmt.Errorf("error while reading body: %v: %w", err, ErrInternal))
			return
		}

		if len(body) == 0 {
			handleError(w, fmt.Errorf("order number is empty: %v: %w", err, ErrBadRequest))
			return
		}

		orderNumber := string(body)

		if !utils.CheckLuhn(orderNumber) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(http.StatusText(http.StatusUnprocessableEntity)))
			return
		}

		err = ordersService.Register(r.Context(), login, orderNumber)

		if err != nil {
			if errors.Is(err, model.ErrOrderAlreadyRegistered) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(http.StatusText(http.StatusOK)))
				return
			}

			if errors.Is(err, model.ErrOrderAlreadyRegisteredByOtherUser) {
				w.WriteHeader(http.StatusConflict)
				w.Write([]byte(http.StatusText(http.StatusConflict)))
				return
			}

			handleError(w, err)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(http.StatusText(http.StatusAccepted)))
	}
}
