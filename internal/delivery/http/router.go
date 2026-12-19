package http

import (
	"auth-service/internal/crypto"
	"net/http"
)

func NewRouter(h *AuthHandler, nh *NoteHandler, ih *ImageHandler, sh *SettingsHandler, syh *SyncHandler, jwtManager *crypto.JWTManager) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("web")))

	mux.HandleFunc("POST /auth/register", h.Register)
	mux.HandleFunc("POST /auth/register/verify", h.VerifyRegister)
	mux.HandleFunc("POST /auth/login", h.Login)
	mux.HandleFunc("POST /auth/login/confirm", h.ConfirmLogin)

	authMW := AuthMiddleware(jwtManager)
	mux.Handle("GET /profile", authMW(http.HandlerFunc(h.Profile)))
	mux.Handle("GET /notes", authMW(http.HandlerFunc(nh.List)))
	mux.Handle("POST /notes", authMW(http.HandlerFunc(nh.Create)))
	mux.Handle("POST /notes/preview", authMW(http.HandlerFunc(nh.Preview)))
	mux.Handle("POST /notes/share", authMW(http.HandlerFunc(nh.ShareByEmail)))
	mux.Handle("DELETE /notes/{id}", authMW(http.HandlerFunc(nh.Delete)))

	mux.Handle("POST /images", authMW(http.HandlerFunc(ih.Upload)))
	mux.HandleFunc("GET /images/{id}", ih.Get)

	mux.Handle("GET /notes/sync/diff", authMW(http.HandlerFunc(syh.Diff)))
	mux.Handle("POST /notes/sync", authMW(http.HandlerFunc(syh.Push)))
	mux.Handle("POST /notes/sync/pull", authMW(http.HandlerFunc(syh.PullNote)))
	mux.Handle("POST /notes/sync/push-file", authMW(http.HandlerFunc(syh.PushSingleFile)))

	mux.Handle("GET /settings", authMW(http.HandlerFunc(sh.Get)))
	mux.Handle("PUT /settings", authMW(http.HandlerFunc(sh.Update)))

	return mux
}
