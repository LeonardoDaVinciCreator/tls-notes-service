package storage

import (
	"auth-service/internal/domain"
	"context"
	"sort"
	"sync"
)

type MemoryNoteRepo struct {
	mu    sync.RWMutex
	notes map[string]*domain.Note
}

func NewMemoryNoteRepo() *MemoryNoteRepo {
	return &MemoryNoteRepo{
		notes: make(map[string]*domain.Note),
	}
}

func (r *MemoryNoteRepo) Create(ctx context.Context, note *domain.Note) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	copyNote := *note
	r.notes[note.ID] = &copyNote
	return nil
}

func (r *MemoryNoteRepo) GetByUserID(ctx context.Context, userID string) ([]*domain.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Note
	for _, n := range r.notes {
		if n.UserID == userID {
			copyNote := *n
			result = append(result, &copyNote)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})

	if result == nil {
		result = []*domain.Note{}
	}
	return result, nil
}

func (r *MemoryNoteRepo) Delete(ctx context.Context, noteID, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	note, exists := r.notes[noteID]
	if !exists {
		return domain.ErrNoteNotFound
	}
	if note.UserID != userID {
		return domain.ErrNoteForbidden
	}

	delete(r.notes, noteID)
	return nil
}
