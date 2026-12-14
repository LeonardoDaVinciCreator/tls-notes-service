package usecase

import (
	"auth-service/internal/domain"
	"context"
	"fmt"
	"strings"
	"time"
)

type NoteUseCase struct {
	repo domain.NoteRepository
}

func NewNoteUseCase(repo domain.NoteRepository) *NoteUseCase {
	return &NoteUseCase{repo: repo}
}

func (uc *NoteUseCase) Create(ctx context.Context, userID, title, content string) (*domain.Note, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)

	if title == "" {
		title = "Без названия"
	}
	if content == "" {
		return nil, fmt.Errorf("текст заметки не может быть пустым")
	}

	note := &domain.Note{
		ID:        fmt.Sprintf("note_%d", time.Now().UnixNano()),
		UserID:    userID,
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}

	if err := uc.repo.Create(ctx, note); err != nil {
		return nil, err
	}
	return note, nil
}

func (uc *NoteUseCase) List(ctx context.Context, userID string) ([]*domain.Note, error) {
	return uc.repo.GetByUserID(ctx, userID)
}

func (uc *NoteUseCase) Delete(ctx context.Context, noteID, userID string) error {
	return uc.repo.Delete(ctx, noteID, userID)
}
