package domain

import (
	"errors"
	"time"
)

var (
	ErrUserNotFound      = errors.New("пользователь не найден")
	ErrUserAlreadyExists = errors.New("пользователь с таким email или телефоном уже существует")
	ErrInvalidPassword   = errors.New("неверные учетные данные")
	ErrEmailNotVerified  = errors.New("аккаунт не подтвержден")
	ErrInvalidOTP        = errors.New("неверный или просроченный код")
	ErrTooManyAttempts   = errors.New("превышено число попыток ввода кода, запросите новый")
	ErrInvalidInput      = errors.New("некорректный формат email, телефона или пароля")
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	PasswordHash string    `json:"-"`
	IsVerified   bool      `json:"is_verified"`
	CreatedAt    time.Time `json:"created_at"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
