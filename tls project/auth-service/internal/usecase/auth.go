package usecase

import (
	"auth-service/internal/crypto"
	"auth-service/internal/domain"
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode"
)

type AuthUseCase struct {
	users  domain.UserRepository
	otps   domain.OTPRepository
	mailer domain.EmailSender
	jwt    *crypto.JWTManager
}

func NewAuthUseCase(u domain.UserRepository, o domain.OTPRepository, m domain.EmailSender, j *crypto.JWTManager) *AuthUseCase {
	return &AuthUseCase{users: u, otps: o, mailer: m, jwt: j}
}

func normalizeEmail(raw string) (string, error) {
	cleaned := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(cleaned)
	if err != nil || addr.Address != cleaned {
		return "", domain.ErrInvalidInput
	}
	return cleaned, nil
}

func normalizePhone(raw string) (string, error) {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	if len(digits) == 11 && (strings.HasPrefix(digits, "7") || strings.HasPrefix(digits, "8")) {
		return "+7" + digits[1:], nil
	}
	if len(digits) == 10 {
		return "+7" + digits, nil
	}
	return "", domain.ErrInvalidInput
}

func (uc *AuthUseCase) Register(ctx context.Context, rawEmail, rawPhone, password string) error {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return fmt.Errorf("некорректный email")
	}

	phone, err := normalizePhone(rawPhone)
	if err != nil {
		return fmt.Errorf("некорректный номер телефона (ожидается +7...)")
	}

	if len(password) < 8 {
		return fmt.Errorf("пароль должен содержать минимум 8 символов")
	}

	if uc.users.ExistsVerified(ctx, email, phone) {
		return domain.ErrUserAlreadyExists
	}

	hash, err := crypto.HashPassword(password)
	if err != nil {
		return err
	}

	user := &domain.User{
		ID:           fmt.Sprintf("usr_%d", time.Now().UnixNano()),
		Email:        email,
		Phone:        phone,
		PasswordHash: hash,
		IsVerified:   false,
		CreatedAt:    time.Now(),
	}

	if err := uc.users.Save(ctx, user); err != nil {
		return err
	}

	return uc.sendOTP(ctx, "register:"+user.ID, email, "Подтверждение регистрации")
}

func (uc *AuthUseCase) VerifyRegister(ctx context.Context, rawEmail, code string) (*domain.TokenPair, error) {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return nil, err
	}

	user, err := uc.users.GetByIdentifier(ctx, email)
	if err != nil {
		return nil, err
	}

	if err := uc.otps.VerifyAndDelete(ctx, "register:"+user.ID, crypto.HashOTP(strings.TrimSpace(code))); err != nil {
		return nil, err
	}

	if err := uc.users.MarkVerified(ctx, user.ID); err != nil {
		return nil, err
	}

	return uc.issueTokens(user.ID)
}

func (uc *AuthUseCase) Login(ctx context.Context, rawEmail, rawPhone, password string) error {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return fmt.Errorf("некорректный email")
	}

	phone, err := normalizePhone(rawPhone)
	if err != nil {
		return fmt.Errorf("некорректный номер телефона")
	}

	user, err := uc.users.GetByEmailAndPhone(ctx, email, phone)
	if err != nil {
		return fmt.Errorf("неверный email, телефон или пароль")
	}

	if !user.IsVerified {
		return domain.ErrEmailNotVerified
	}

	if !crypto.CheckPassword(password, user.PasswordHash) {
		return fmt.Errorf("неверный email, телефон или пароль")
	}

	return uc.sendOTP(ctx, "login:"+user.ID, user.Email, "Код для входа в аккаунт")
}

func (uc *AuthUseCase) ConfirmLogin(ctx context.Context, rawEmail, code string) (*domain.TokenPair, error) {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return nil, err
	}

	user, err := uc.users.GetByIdentifier(ctx, email)
	if err != nil {
		return nil, err
	}

	if err := uc.otps.VerifyAndDelete(ctx, "login:"+user.ID, crypto.HashOTP(strings.TrimSpace(code))); err != nil {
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

func (uc *AuthUseCase) issueTokens(userID string) (*domain.TokenPair, error) {
	access, refresh, err := uc.jwt.GenerateTokens(userID)
	if err != nil {
		return nil, err
	}
	return &domain.TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}
