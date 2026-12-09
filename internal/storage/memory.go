package storage

import (
	"auth-service/internal/domain"
	"context"
	"sync"
	"time"
)

type MemoryUserRepo struct {
	mu    sync.RWMutex
	users map[string]*domain.User
}

func NewMemoryUserRepo() *MemoryUserRepo {
	return &MemoryUserRepo{users: make(map[string]*domain.User)}
}

func (r *MemoryUserRepo) Save(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id, existing := range r.users {
		if existing.Email == user.Email || existing.Phone == user.Phone {
			if existing.IsVerified {
				return domain.ErrUserAlreadyExists
			}
			delete(r.users, id)
		}
	}

	copyUser := *user
	r.users[user.ID] = &copyUser
	return nil
}

func (r *MemoryUserRepo) ExistsVerified(ctx context.Context, email, phone string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, u := range r.users {
		if u.IsVerified && (u.Email == email || u.Phone == phone) {
			return true
		}
	}
	return false
}

func (r *MemoryUserRepo) GetByIdentifier(ctx context.Context, identifier string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, u := range r.users {
		if u.Email == identifier || u.Phone == identifier {
			copyUser := *u
			return &copyUser, nil
		}
	}
	return nil, domain.ErrUserNotFound
}

func (r *MemoryUserRepo) GetByEmailAndPhone(ctx context.Context, email, phone string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, u := range r.users {
		if u.Email == email && u.Phone == phone {
			copyUser := *u
			return &copyUser, nil
		}
	}
	return nil, domain.ErrUserNotFound
}

func (r *MemoryUserRepo) MarkVerified(ctx context.Context, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[userID]
	if !exists {
		return domain.ErrUserNotFound
	}
	user.IsVerified = true
	return nil
}

type otpItem struct {
	hash      string
	attempts  int
	expiresAt time.Time
}

type MemoryOTPRepo struct {
	mu    sync.RWMutex
	codes map[string]otpItem
}

func NewMemoryOTPRepo() *MemoryOTPRepo {
	repo := &MemoryOTPRepo{codes: make(map[string]otpItem)}
	go repo.cleanupLoop()
	return repo
}

func (r *MemoryOTPRepo) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	for range ticker.C {
		r.mu.Lock()
		now := time.Now()
		for k, item := range r.codes {
			if now.After(item.expiresAt) {
				delete(r.codes, k)
			}
		}
		r.mu.Unlock()
	}
}

func (r *MemoryOTPRepo) SaveCode(ctx context.Context, key string, codeHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.codes[key] = otpItem{
		hash:      codeHash,
		attempts:  0,
		expiresAt: time.Now().Add(5 * time.Minute),
	}
	return nil
}

func (r *MemoryOTPRepo) VerifyAndDelete(ctx context.Context, key string, codeHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	item, exists := r.codes[key]
	if !exists || time.Now().After(item.expiresAt) {
		delete(r.codes, key)
		return domain.ErrInvalidOTP
	}

	if item.hash != codeHash {
		item.attempts++
		if item.attempts >= 3 {
			delete(r.codes, key)
			return domain.ErrTooManyAttempts
		}
		r.codes[key] = item
		return domain.ErrInvalidOTP
	}

	delete(r.codes, key)
	return nil
}
