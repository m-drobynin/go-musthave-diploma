package storage

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
)

const userFields = `login, password_hash, current_points`
const insertUserSQL = `INSERT INTO users (` + userFields + `) VALUES ($1, $2, $3, $4)`
const findUserSQL = `SELECT ` + userFields + ` FROM users WHERE login=$1`
const addPointsSQL = `UPDATE users SET current_points=current_points+$2 WHERE login=$1`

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
		CurrentPoints: 0,
	}

	_, err := psDb.db.ExecContext(ctx, insertUserSQL, user.Login, user.PasswordHash, 0, 0)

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

func (psDb *UsersDB) AddPoints(ctx context.Context, login string, points float64) error {
	_, err := psDb.db.ExecContext(ctx, addPointsSQL, login, points)
	return err
}
