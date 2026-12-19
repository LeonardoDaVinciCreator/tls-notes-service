package http

import (
	"auth-service/internal/config"
	"auth-service/internal/domain"
	"auth-service/internal/syncer"
	"auth-service/internal/usecase"
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

type SyncHandler struct {
	db *sql.DB
	noteUC *usecase.NoteUseCase
	cfg *config.Config
}

func NewSyncHandler(db *sql.DB, noteUC *usecase.NoteUseCase, cfg *config.Config) *SyncHandler {
	return &SyncHandler{db: db, noteUC: noteUC, cfg: cfg}
}

func (h *SyncHandler) Diff(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(string)
	notes, err := h.noteUC.List(r.Context(), userID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	bundle := syncer.PrepareExportBundle(h.db, notes)
	gitURL, gitToken, ydToken, ydFolder := h.cfg.GetSync()

	gitMap, _ := syncer.PullFromGit(r.Context(), userID, gitURL, gitToken)
	ydMap, _ := syncer.PullFromYaDisk(r.Context(), userID, ydToken, ydFolder)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"git":    syncer.CompareBundle(bundle, gitMap),
		"yadisk": syncer.CompareBundle(bundle, ydMap),
	})

}

func (h *SyncHandler) Push(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(string)
	var req struct {
		Target string `json:"target"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Target == "" {
		req.Target = "all"
	}

	notes, err := h.noteUC.List(r.Context(), userID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	bundle := syncer.PrepareExportBundle(h.db, notes)
	gitURL, gitToken, ydToken, ydFolder := h.cfg.GetSync()
	var done []string

	if req.Target == "git" || req.Target == "all" {
		if gitURL != "" {
			if err := syncer.PushToGit(r.Context(), userID, bundle, gitURL, gitToken); err != nil {
				respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Git: " + err.Error()})
				return
			}
			done = append(done, "GitHub")
		} else if req.Target == "git" {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "укажите GIT_URL в .env"})
			return
		}
	}

	if req.Target == "yadisk" || req.Target == "all" {
		if ydToken != "" {
			if err := syncer.UploadToYaDisk(r.Context(), userID, bundle, ydToken, ydFolder); err != nil {
				respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Яндекс Диск: " + err.Error()})
				return
			}
			done = append(done, "Яндекс Диск")
		} else if req.Target == "yadisk" {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "укажите YADISK_TOKEN в .env"})
			return
		}
	}

	if len(done) == 0 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "заполните GIT_URL и YADISK_TOKEN в Настройках .env"})
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "Выгружено в папку " + userID + " (с картинками в assets/): " + strings.Join(done, " и "),
	})
}

var assetRelRegex = regexp.MustCompile(`\(\./assets/([^).]+)\.[a-zA-Z0-9]+\)`)

func (h *SyncHandler) PullNote(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(string)
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный JSON"})
		return
	}

	restoredContent := assetRelRegex.ReplaceAllString(strings.TrimSpace(req.Content), `(attachment:$1)`)

	res, err := h.db.ExecContext(r.Context(),
		`UPDATE notes SET content = $1 WHERE user_id = $2 AND LOWER(title) = LOWER($3)`,
		restoredContent, userID, strings.TrimSpace(req.Title),
	)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if rows, _ := res.RowsAffected(); rows == 0 {
		if _, err := h.noteUC.Create(r.Context(), userID, req.Title, restoredContent); err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Заметка обновлена в БД"})
}

func (h *SyncHandler) PushSingleFile(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(UserIDKey).(string)
	var req struct {
		Target       string `json:"target"`
		Filename     string `json:"filename"`
		Content      string `json:"content"`
		DeleteRemote bool   `json:"delete_remote"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный JSON"})
		return
	}
	if req.Filename == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "не указано имя файла"})
		return
	}

	gitURL, gitToken, ydToken, ydFolder := h.cfg.GetSync()

	if req.DeleteRemote {
		if req.Target == "git" {
			if err := syncer.DeleteFromGit(r.Context(), userID, req.Filename, gitURL, gitToken); err != nil {
				respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Git: " + err.Error()})
				return
			}
			respondJSON(w, http.StatusOK, map[string]string{"message": "Файл «" + req.Filename + "» удалён из GitHub"})
			return
		}
		if req.Target == "yadisk" {
			if err := syncer.DeleteFromYaDisk(r.Context(), userID, req.Filename, ydToken, ydFolder); err != nil {
				respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Яндекс Диск: " + err.Error()})
				return
			}
			respondJSON(w, http.StatusOK, map[string]string{"message": "Файл «" + req.Filename + "» удалён с Яндекс Диска"})
			return
		}
	}

	title := strings.TrimSuffix(req.Filename, ".md")
	body := assetRelRegex.ReplaceAllString(req.Content, `(attachment:$1)`)
	body = strings.TrimPrefix(body, "# "+title+"\n\n")
	bundle := syncer.PrepareExportBundle(h.db, []*domain.Note{{Title: title, Content: body}})

	if req.Target == "git" {
		if err := syncer.PushToGit(r.Context(), userID, bundle, gitURL, gitToken); err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Git: " + err.Error()})
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"message": "Файл «" + req.Filename + "» и картинки отправлены в GitHub"})
		return
	}

	if req.Target == "yadisk" {
		if err := syncer.UploadToYaDisk(r.Context(), userID, bundle, ydToken, ydFolder); err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Яндекс Диск: " + err.Error()})
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"message": "Файл «" + req.Filename + "» и картинки загружены на Яндекс Диск"})
		return
	}

	respondJSON(w, http.StatusBadRequest, map[string]string{"error": "неизвестный источник"})
}
