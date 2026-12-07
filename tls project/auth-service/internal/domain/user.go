package domain

import (
	"errors"
	"time"
)

var (
	ErrUserNotFound = errors.New("пользователь не найден")
	ErrUserAlreadyExists = errors.New("пользователь с таким email уже существует")
	ErrInvalidPassword = errors.New("неверный пароль")
	ErrEmailNotVerified = errors.New("email не подтвержден")
	ErrInvalidOTP = errors.New("неверный или просроченный код")
)

type User struct {
	ID string `json:"id"`
	Email string `json:"email"`
	PasswordHash string `json:"-"` // Не отдаем хеш в JSON
	IsVerified bool `json:"is_verified"`
	CreatedAt time.Time `json:"created_at"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
