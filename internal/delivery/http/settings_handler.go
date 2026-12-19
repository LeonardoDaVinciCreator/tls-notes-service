package http

import (
	"auth-service/internal/config"
	"encoding/json"
	"net/http"
)

type SettingsHandler struct {
	cfg *config.Config
}

func NewSettingsHandler(cfg *config.Config) *SettingsHandler {
	return &SettingsHandler{cfg: cfg}
}

func (h *SettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	host, port, user, pass := h.cfg.GetSMTP()
	gitURL, gitToken, ydToken, ydFolder := h.cfg.GetSync()

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"smtp_host": host,
		"smtp_port": port,
		"smtp_user": user,
		"password_set": pass != "",
		"git_url": gitURL,
		"git_token_set": gitToken != "",
		"yadisk_token_set": ydToken != "",
		"yadisk_folder": ydFolder,
	})
}

func (h *SettingsHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req config.AppSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный формат JSON"})
		return
	}

	if err := h.cfg.UpdateAll(req); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "не удалось сохранить .env: " + err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Настройки сохранены в .env и применены"})
}
