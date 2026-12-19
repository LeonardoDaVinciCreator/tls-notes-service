package http

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ImageHandler struct {
	db *sql.DB
}

func NewImageHandler(db *sql.DB) *ImageHandler {
	return &ImageHandler{db: db}
}

func (h *ImageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDKey).(string)
	if !ok || userID == "" {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "не авторизован"})
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "файл слишком большой (макс. 10 МБ)"})
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "файл не передан"})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка чтения файла"})
		return
	}

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	imgID := fmt.Sprintf("img_%d", time.Now().UnixNano())
	_, err = h.db.ExecContext(r.Context(),
		`INSERT INTO images (id, user_id, content_type, data, created_at) VALUES ($1, $2, $3, $4, $5)`,
		imgID, userID, contentType, data, time.Now(),
	)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "ошибка сохранения в БД: " + err.Error()})
		return
	}

	respondJSON(w, http.StatusCreated, map[string]string{"id": imgID})
}

func (h *ImageHandler) Get(w http.ResponseWriter, r *http.Request) {
	imgID := r.PathValue("id")
	var contentType string
	var data []byte

	err := h.db.QueryRowContext(r.Context(), `SELECT content_type, data FROM images WHERE id = $1`, imgID).Scan(&contentType, &data)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000")
	w.Write(data)
}
