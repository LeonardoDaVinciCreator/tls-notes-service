package usecase

import (
	"auth-service/internal/crypto"
	"auth-service/internal/domain"
	"context"
	"fmt"
	"time"
)

type AuthUseCase struct {
	users domain.UserRepository
	otps domain.OTPRepository
	mailer domain.EmailSender
	jwt *crypto.JWTManager
}

func NewAuthUseCase(u domain.UserRepository, o domain.OTPRepository, m domain.EmailSender, j *crypto.JWTManager) *AuthUseCase {
	return &AuthUseCase{users: u, otps: o, mailer: m, jwt: j}
}

func (uc *AuthUseCase) Register(ctx context.Context, email, password string) error {
	hash, err := crypto.HashPassword(password)
	if err != nil {
		return err
	}

	user := &domain.User{
		ID:           fmt.Sprintf("usr_%d", time.Now().UnixNano()),
		Email:        email,
		PasswordHash: hash,
		IsVerified:   false,
		CreatedAt:    time.Now(),
	}

	if err := uc.users.Create(ctx, user); err != nil {
		return err
	}

	return uc.sendOTP(ctx, "register:"+email, email, "Подтверждение регистрации")
}

func (uc *AuthUseCase) VerifyRegister(ctx context.Context, email, code string) (*domain.TokenPair, error) {
	if err := uc.verifyOTP(ctx, "register:"+email, code); err != nil {
		return nil, err
	}

	if err := uc.users.MarkVerified(ctx, email); err != nil {
		return nil, err
	}

	user, err := uc.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	return uc.issueTokens(user.ID)
}

func (uc *AuthUseCase) Login(ctx context.Context, email, password string) error {
	user, err := uc.users.GetByEmail(ctx, email)
	if err != nil {
		return domain.ErrInvalidPassword
	}

	if !user.IsVerified {
		return domain.ErrEmailNotVerified
	}

	if !crypto.CheckPassword(password, user.PasswordHash) {
		return domain.ErrInvalidPassword
	}

	return uc.sendOTP(ctx, "login:"+email, email, "Код для входа в аккаунт")
}

func (uc *AuthUseCase) ConfirmLogin(ctx context.Context, email, code string) (*domain.TokenPair, error) {
	if err := uc.verifyOTP(ctx, "login:"+email, code); err != nil {
		return nil, err
	}

	user, err := uc.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	return uc.issueTokens(user.ID)
}

func (uc *AuthUseCase) sendOTP(ctx context.Context, key, email, subject string) error {
	code, err := crypto.GenerateOTP()
	if err != nil {
		return err
	}
	if err := uc.otps.SaveCode(ctx, key, crypto.HashOTP(code)); err != nil {
		return err
	}
	return uc.mailer.SendCode(email, subject, code)
}

func (uc *AuthUseCase) verifyOTP(ctx context.Context, key, code string) error {
	savedHash, err := uc.otps.GetCode(ctx, key)
	if err != nil {
		return err
	}
	if savedHash != crypto.HashOTP(code) {
		return domain.ErrInvalidOTP
	}
	return uc.otps.DeleteCode(ctx, key)
}

func (uc *AuthUseCase) issueTokens(userID string) (*domain.TokenPair, error) {
	access, refresh, err := uc.jwt.GenerateTokens(userID)
	if err != nil {
		return nil, err
	}
	return &domain.TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}
