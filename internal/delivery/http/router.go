package http

import (
	"auth-service/internal/crypto"
	"net/http"
)

func NewRouter(h *AuthHandler, nh *NoteHandler, sh *SettingsHandler, jwtManager *crypto.JWTManager) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("web")))

	mux.HandleFunc("POST /auth/register", h.Register)
	mux.HandleFunc("POST /auth/register/verify", h.VerifyRegister)
	mux.HandleFunc("POST /auth/login", h.Login)
	mux.HandleFunc("POST /auth/login/confirm", h.ConfirmLogin)

	authMW := AuthMiddleware(jwtManager)
	mux.Handle("GET /profile", authMW(http.HandlerFunc(h.Profile)))
	mux.Handle("GET /notes", authMW(http.HandlerFunc(nh.List)))
	mux.Handle("POST /notes/preview", authMW(http.HandlerFunc(nh.Preview)))
	mux.Handle("POST /notes", authMW(http.HandlerFunc(nh.Create)))
	mux.Handle("DELETE /notes/{id}", authMW(http.HandlerFunc(nh.Delete)))
	mux.Handle("GET /settings", authMW(http.HandlerFunc(sh.Get)))
	mux.Handle("PUT /settings", authMW(http.HandlerFunc(sh.Update)))

	mux.Handle("POST /notes/share", authMW(http.HandlerFunc(nh.ShareByEmail)))

	mux.Handle("POST /images", authMW(http.HandlerFunc(nh.UploadImage)))
	mux.HandleFunc("GET /images/{id}", nh.GetImage)

	return mux
}
