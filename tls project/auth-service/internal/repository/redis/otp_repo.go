package redis

import (
	"auth-service/internal/domain"
	"context"
	"sync"
	"time"
)

type otpItem struct {
	hash string
	expiresAt time.Time
}

type MemoryOTPRepo struct {
	mu sync.RWMutex
	codes map[string]otpItem
}

func NewMemoryOTPRepo() *MemoryOTPRepo {
	return &MemoryOTPRepo{codes: make(map[string]otpItem)}
}

func (r *MemoryOTPRepo) SaveCode(ctx context.Context, key string, codeHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.codes[key] = otpItem{
		hash: codeHash,
		expiresAt: time.Now().Add(5 * time.Minute),
	}
	return nil
}

func (r *MemoryOTPRepo) GetCode(ctx context.Context, key string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, exists := r.codes[key]
	if !exists || time.Now().After(item.expiresAt) {
		return "", domain.ErrInvalidOTP
	}
	return item.hash, nil
}

func (r *MemoryOTPRepo) DeleteCode(ctx context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.codes, key)
	return nil
}
