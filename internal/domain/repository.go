package domain

import "context"

type UserRepository interface {
	Save(ctx context.Context, user *User) error
	GetByIdentifier(ctx context.Context, identifier string) (*User, error)
	GetByEmailAndPhone(ctx context.Context, email, phone string) (*User, error)
	ExistsVerified(ctx context.Context, email, phone string) bool
	MarkVerified(ctx context.Context, userID string) error
}

type OTPRepository interface {
	SaveCode(ctx context.Context, key string, codeHash string) error
	VerifyAndDelete(ctx context.Context, key string, codeHash string) error
}

type EmailSender interface {
	SendCode(toEmail, subject, code string) error
}
