package storage

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
)

const orderFields = `number, login, status, accural, uploaded_at`
const insertOrderSQL = `INSERT INTO orders (` + orderFields + `) VALUES ($1, $2, $3, $4, $5)`
const getUserOrdersSQL = `SELECT ` + orderFields + ` FROM orders WHERE login=$1`
const updateStatusSQL = `UPDATE orders SET status=$2 WHERE number=$1`
const updateAccuralSQL = `UPDATE orders SET accural=$2 WHERE number=$1`

type OrdersDB struct {
	db *sql.DB
}

func NewOrdersDB(db *sql.DB) *OrdersDB {
	res := &OrdersDB{
		db: db,
	}

	return res
}

func (psDb *OrdersDB) Create(ctx context.Context, login string, orderNumber string) (*model.Order, error) {
	order := &model.Order{
		Number:     orderNumber,
		Login:      login,
		Status:     model.OrderStatusNew,
		Accural:    0,
		UploadedAt: time.Now(),
	}

	_, err := psDb.db.ExecContext(ctx, insertOrderSQL, orderNumber, login, order.Status, order.Accural, order.UploadedAt.UTC())

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation && pgErr.ConstraintName == "idx_unique_user_order" {
			return nil, model.ErrOrderAlreadyRegisteredByOtherUser
		}

		return nil, model.ErrOrderAlreadyRegistered
	}

	return order, nil
}

func (psDb *OrdersDB) GetUserOrders(ctx context.Context, login string) (*[]model.Order, error) {
	rows, err := psDb.db.QueryContext(ctx, getUserOrdersSQL, login)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var result []model.Order

	for rows.Next() {
		var orderRow model.Order
		err = rows.Scan(&orderRow.Number, &orderRow.Login, &orderRow.Status, &orderRow.Accural, &orderRow.UploadedAt)

		if err != nil {
			return nil, err
		}

		result = append(result, orderRow)
	}

	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (psDb *OrdersDB) UpdateStatus(ctx context.Context, orderNumber string, status string) error {
	_, err := psDb.db.ExecContext(ctx, updateStatusSQL, orderNumber, status)
	return err
}

func (psDb *OrdersDB) UpdateAccural(ctx context.Context, orderNumber string, accural float64) error {
	_, err := psDb.db.ExecContext(ctx, updateAccuralSQL, orderNumber, accural)
	return err
}
