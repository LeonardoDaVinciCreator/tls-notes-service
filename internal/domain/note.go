package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNoteNotFound  = errors.New("заметка не найдена")
	ErrNoteForbidden = errors.New("нет доступа к этой заметке")
)

type Note struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type NoteRepository interface {
	Create(ctx context.Context, note *Note) error
	GetByUserID(ctx context.Context, userID string) ([]*Note, error)
	Delete(ctx context.Context, noteID, userID string) error
}
