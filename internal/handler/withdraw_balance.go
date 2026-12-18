package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/service"
	"github.com/m-drobynin/go-musthave-diploma/internal/utils"
)

// Запрос на списание средств
// Хендлер: POST /api/user/balance/withdraw
// Хендлер доступен только авторизованному пользователю. Номер заказа представляет собой гипотетический номер нового заказа пользователя, в счёт оплаты которого списываются баллы.
// Примечание: для успешного списания достаточно успешной регистрации запроса, никаких внешних систем начисления не предусмотрено и не требуется реализовывать.
// Формат запроса:
// POST /api/user/balance/withdraw HTTP/1.1
// Content-Type: application/json

// {
//     "order": "2377225624",
//     "sum": 751
// }
// Здесь order — номер заказа, а sum — сумма баллов к списанию в счёт оплаты.
// Возможные коды ответа:
// 200 — успешная обработка запроса;
// 401 — пользователь не авторизован;
// 402 — на счету недостаточно средств;
// 422 — неверный номер заказа;
// 500 — внутренняя ошибка сервера.

func BuildWithdrawBalanceHandler(withdrawalsService service.WithdrawalsService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		loginValue := r.Context().Value(model.UserLoginKey)

		if loginValue == nil {
			handleError(w, model.ErrInvalidLogin)
			return
		}

		login := loginValue.(string)

		if r.Header.Get("Content-Type") != "application/json" {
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
			handleError(w, fmt.Errorf("body is empty: %v: %w", err, ErrBadRequest))
			return
		}

		var request WithdrawRequest

		if err = json.Unmarshal(body, &request); err != nil {
			handleError(w, fmt.Errorf("error while unmarshalling: %v: %w", err, ErrBadRequest))
			return
		}

		if !utils.CheckLuhn(request.Order) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(http.StatusText(http.StatusUnprocessableEntity)))
			return
		}

		err = withdrawalsService.Withdraw(r.Context(), login, request.Order, request.Sum)

		if err != nil {
			if errors.Is(err, model.ErrInsufficientBalance) {
				w.WriteHeader(http.StatusPaymentRequired)
				w.Write([]byte(http.StatusText(http.StatusPaymentRequired)))
				return
			}

			handleError(w, err)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}
