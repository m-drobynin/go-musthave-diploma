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

const withdrawalFields = `order_number, login, sum, processed_at`
const insertWithdrawalSQL = `INSERT INTO withdrawals (` + withdrawalFields + `) VALUES ($1, $2, $3, $4)`
const getWithdrawalByOrderSQL = `SELECT ` + withdrawalFields + ` FROM withdrawals WHERE order_number = $1`
const getUserWithdrawalsSQL = `SELECT ` + withdrawalFields + ` FROM withdrawals WHERE login=$1 ORDER BY processed_at DESC`
const getUserWithdrawalSumSQL = `SELECT SUM(sum) FROM withdrawals WHERE login=$1`
const subtractUserPointsSQL = `UPDATE users SET current_points=current_points-$2 WHERE login=$1 AND current_points>=$2`

type WithdrawalsDB struct {
	db *sql.DB
}

func NewWithdrawalsDB(db *sql.DB) *WithdrawalsDB {
	res := &WithdrawalsDB{
		db: db,
	}

	return res
}

func (psDb *WithdrawalsDB) Create(ctx context.Context, login string, orderNumber string, sum decimal.Decimal) error {
	tx, err := psDb.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, insertWithdrawalSQL, orderNumber, login, sum, time.Now().UTC())

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return model.ErrWithdrawalAlreadyExists
		}

		return err
	}

	res, err := tx.ExecContext(ctx, subtractUserPointsSQL, login, sum)

	if err != nil {
		return err
	}

	rowsNumber, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rowsNumber == 0 {
		return model.ErrInsufficientBalance
	}

	return tx.Commit()
}

func (psDb *WithdrawalsDB) GetUserWithdrawals(ctx context.Context, login string) (*[]model.Withdrawal, error) {
	rows, err := psDb.db.QueryContext(ctx, getUserWithdrawalsSQL, login)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var result []model.Withdrawal

	for rows.Next() {
		var row model.Withdrawal
		err = rows.Scan(&row.OrderNumber, &row.Login, &row.Sum, &row.ProcessedAt)

		if err != nil {
			return nil, err
		}

		result = append(result, row)
	}

	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (psDb *WithdrawalsDB) GetUserWithdrawalSum(ctx context.Context, login string) (decimal.Decimal, error) {
	row := psDb.db.QueryRowContext(ctx, getUserWithdrawalSumSQL, login)

	var sum decimal.NullDecimal
	err := row.Scan(&sum)

	if err != nil || !sum.Valid {
		return decimal.Zero, err
	}

	_, err = sum.Value()

	if err != nil {
		return decimal.Zero, err
	}

	return sum.Decimal, nil
}

func (psDb *WithdrawalsDB) GetByOrderNumber(ctx context.Context, orderNumber string) (*model.Withdrawal, error) {
	row := psDb.db.QueryRowContext(ctx, getWithdrawalByOrderSQL, orderNumber)

	var withdrawal model.Withdrawal

	err := row.Scan(&withdrawal.OrderNumber, &withdrawal.Login, &withdrawal.Sum, &withdrawal.ProcessedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrDBNotFound
		}

		return nil, err
	}

	return &withdrawal, nil
}
