package http

import (
	"auth-service/internal/domain"
	"auth-service/internal/markdown"
	"auth-service/internal/usecase"
	"encoding/json"
	"errors"
	"net/http"
)

type NoteHandler struct {
	uc *usecase.NoteUseCase
}

func NewNoteHandler(uc *usecase.NoteUseCase) *NoteHandler {
	return &NoteHandler{uc: uc}
}

type createNoteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type noteResponse struct {
	*domain.Note
	HTML  string   `json:"html"`
	Links []string `json:"links"`
}

func toNoteResponse(n *domain.Note) noteResponse {
	return noteResponse{
		Note:  n,
		HTML:  markdown.RenderHTML(n.Content),
		Links: markdown.ExtractLinks(n.Content),
	}
}

func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDKey).(string)
	if !ok || userID == "" {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "не авторизован"})
		return
	}

	var req createNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный формат JSON"})
		return
	}

	note, err := h.uc.Create(r.Context(), userID, req.Title, req.Content)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, http.StatusCreated, toNoteResponse(note))
}

func (h *NoteHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDKey).(string)
	if !ok || userID == "" {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "не авторизован"})
		return
	}

	notes, err := h.uc.List(r.Context(), userID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	resp := make([]noteResponse, 0, len(notes))
	for _, n := range notes {
		resp = append(resp, toNoteResponse(n))
	}

	respondJSON(w, http.StatusOK, resp)
}

func (h *NoteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDKey).(string)
	if !ok || userID == "" {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "не авторизован"})
		return
	}

	noteID := r.PathValue("id")
	if noteID == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "не указан ID заметки"})
		return
	}

	err := h.uc.Delete(r.Context(), noteID, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNoteForbidden) {
			respondJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
			return
		}
		respondJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "заметка удалена"})
}

func (h *NoteHandler) Preview(w http.ResponseWriter, r *http.Request) {
	var req createNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный JSON"})
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"html":  markdown.RenderHTML(req.Content),
		"links": markdown.ExtractLinks(req.Content),
	})
}
