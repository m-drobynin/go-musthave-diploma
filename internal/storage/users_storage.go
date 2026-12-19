package storage

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/shopspring/decimal"
)

const userFields = `login, password_hash, current_points`
const insertUserSQL = `INSERT INTO users (` + userFields + `) VALUES ($1, $2, $3)`
const findUserSQL = `SELECT ` + userFields + ` FROM users WHERE login=$1`

type UsersDB struct {
	db *sql.DB
}

func NewUsersDB(db *sql.DB) *UsersDB {
	res := &UsersDB{
		db: db,
	}

	return res
}

func (psDb *UsersDB) Create(ctx context.Context, login string, passwordHash string) (*model.User, error) {
	user := model.User{
		Login:         login,
		PasswordHash:  passwordHash,
		CurrentPoints: decimal.Zero,
	}

	_, err := psDb.db.ExecContext(ctx, insertUserSQL, user.Login, user.PasswordHash, 0)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return nil, model.ErrLoginAlreadyTaken
		}

		return nil, err
	}

	return &user, nil
}

func (psDb *UsersDB) GetByLogin(ctx context.Context, login string) (*model.User, error) {
	row := psDb.db.QueryRowContext(ctx, findUserSQL, login)

	var user model.User

	err := row.Scan(&user.Login, &user.PasswordHash, &user.CurrentPoints)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrDBNotFound
		}

		return nil, err
	}

	return &user, nil
}
