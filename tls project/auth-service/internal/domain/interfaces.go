package domain

import "context"

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	MarkVerified(ctx context.Context, email string) error
}

type OTPRepository interface {
	SaveCode(ctx context.Context, key string, codeHash string) error
	GetCode(ctx context.Context, key string) (string, error)
	DeleteCode(ctx context.Context, key string) error
}

type EmailSender interface {
	SendCode(toEmail, subject, code string) error
}
