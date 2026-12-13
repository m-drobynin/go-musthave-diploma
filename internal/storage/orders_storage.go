package storage

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/shopspring/decimal"
)

const orderFields = `number, login, status, accrual, uploaded_at`
const insertOrderSQL = `INSERT INTO orders (` + orderFields + `) VALUES ($1, $2, $3, $4, $5)`
const getUserOrdersSQL = `SELECT ` + orderFields + ` FROM orders WHERE login=$1 ORDER BY uploaded_at DESC`
const getUnprocessedOrdersSQL = `SELECT ` + orderFields + ` FROM orders WHERE status='NEW' OR status='PROCESSING'`
const updateOrderSQL = `UPDATE orders SET status=$2, accrual=$3 WHERE number=$1 AND (status='NEW' OR status='PROCESSING')`
const getOrderSQL = `SELECT ` + orderFields + ` FROM orders WHERE number=$1`
const addPointsSQL = `UPDATE users SET current_points=current_points+$2 WHERE login=$1`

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
		Accrual:    decimal.Zero,
		UploadedAt: time.Now(),
	}

	_, err := psDb.db.ExecContext(ctx, insertOrderSQL, orderNumber, login, order.Status, order.Accrual, order.UploadedAt.UTC())

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return nil, model.ErrOrderAlreadyRegistered
		}

		return nil, err
	}

	return order, nil
}

func (psDb *OrdersDB) GetUserOrders(ctx context.Context, login string) (*[]model.Order, error) {
	return psDb.getOrders(ctx, getUserOrdersSQL, login)
}

func (psDb *OrdersDB) GetUnprocessedOrders(ctx context.Context) (*[]model.Order, error) {
	return psDb.getOrders(ctx, getUnprocessedOrdersSQL)
}

func (psDb *OrdersDB) getOrders(ctx context.Context, sqlStr string, args ...any) (*[]model.Order, error) {
	rows, err := psDb.db.QueryContext(ctx, sqlStr, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var result []model.Order

	for rows.Next() {
		var orderRow model.Order
		err = rows.Scan(&orderRow.Number, &orderRow.Login, &orderRow.Status, &orderRow.Accrual, &orderRow.UploadedAt)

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

func (psDb *OrdersDB) GetOrder(ctx context.Context, orderNumber string) (*model.Order, error) {
	row := psDb.db.QueryRowContext(ctx, getOrderSQL, orderNumber)

	var order model.Order

	err := row.Scan(&order.Number, &order.Login, &order.Status, &order.Accrual, &order.UploadedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrDBNotFound
		}

		return nil, err
	}

	return &order, nil
}

func (psDb *OrdersDB) UpdateOrder(ctx context.Context, orderNumber string, login string, accrualStatus string, accrual decimal.Decimal) error {
	tx, err := psDb.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	orderStatus := accrualStatus

	if accrualStatus == model.AccrualStatusRegistered {
		orderStatus = model.OrderStatusProcessing
	}

	res, err := tx.ExecContext(ctx, updateOrderSQL, orderNumber, orderStatus, accrual)

	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return model.ErrNotUpdated
	}

	if accrualStatus == model.AccrualStatusProcessed && accrual.GreaterThan(decimal.Zero) {
		_, err = tx.ExecContext(ctx, addPointsSQL, login, accrual)

		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
