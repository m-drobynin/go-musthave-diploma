package service

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/golang-jwt/jwt/v4"
	"github.com/m-drobynin/go-musthave-diploma/internal/model"
	"github.com/m-drobynin/go-musthave-diploma/internal/storage"
)

type UsersService interface {
	Register(ctx context.Context, login string, password string) (*model.LoginResult, error)
	Login(ctx context.Context, login string, password string) (*model.LoginResult, error)
	GetUser(ctx context.Context, login string) (*model.User, error)
	AuthenticateUser(ctx context.Context, jwtToken string) (*model.User, error)
}

type UsersServiceImpl struct {
	db        storage.UsersDBProvider
	jwtSecret string
}

func NewUsersServiceImpl(db storage.UsersDBProvider, jwtSecret string) *UsersServiceImpl {
	service := &UsersServiceImpl{
		db:        db,
		jwtSecret: jwtSecret,
	}

	return service
}

func (service *UsersServiceImpl) Register(ctx context.Context, login string, password string) (*model.LoginResult, error) {
	if login == "" || password == "" {
		return nil, model.ErrIncorrectLogin
	}

	hash, err := hashPassword(password)

	if err != nil {
		return nil, err
	}

	user, err := service.db.Create(ctx, login, hash)

	if err != nil {
		return nil, err
	}

	token, err := service.buildJWT(login)

	if err != nil {
		return nil, err
	}

	result := model.LoginResult{
		User:  *user,
		Token: token,
	}

	return &result, nil
}

func (service *UsersServiceImpl) Login(ctx context.Context, login string, password string) (*model.LoginResult, error) {
	if login == "" || password == "" {
		return nil, model.ErrIncorrectLogin
	}

	user, err := service.db.GetByLogin(ctx, login)

	if err != nil {
		if errors.Is(err, model.ErrDBNotFound) {
			return nil, model.ErrInvalidLogin
		}

		return nil, err
	}

	if !checkPassword(password, user.PasswordHash) {
		return nil, model.ErrInvalidLogin
	}

	token, err := service.buildJWT(login)

	if err != nil {
		return nil, err
	}

	result := model.LoginResult{
		User:  *user,
		Token: token,
	}

	return &result, nil
}

func (service *UsersServiceImpl) GetUser(ctx context.Context, login string) (*model.User, error) {
	return service.db.GetByLogin(ctx, login)
}

func (service *UsersServiceImpl) AuthenticateUser(ctx context.Context, tokenString string) (*model.User, error) {
	claims := &model.TokenClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("%w: %v", model.ErrUnexpectedSigning, t.Header["alg"])
			}

			return []byte(service.jwtSecret), nil
		})

	if err != nil {
		return nil, fmt.Errorf("%w: %w", model.ErrInvalidJWT, err)
	}

	if !token.Valid {
		return nil, model.ErrInvalidJWT
	}

	user, err := service.GetUser(ctx, claims.Login)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (service *UsersServiceImpl) buildJWT(login string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, model.TokenClaims{
		Login: login,
	})

	tokenString, err := token.SignedString([]byte(service.jwtSecret))

	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func hashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func checkPassword(password, hashed string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password))
	return err == nil
}
