package http

import (
	"auth-service/internal/crypto"
	"net/http"
)

func NewRouter(h *AuthHandler, jwtManager *crypto.JWTManager) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("web")))

	mux.HandleFunc("POST /auth/register", h.Register)
	mux.HandleFunc("POST /auth/register/verify", h.VerifyRegister)
	mux.HandleFunc("POST /auth/login", h.Login)
	mux.HandleFunc("POST /auth/login/confirm", h.ConfirmLogin)

	authMW := AuthMiddleware(jwtManager)
	mux.Handle("GET /profile", authMW(http.HandlerFunc(h.Profile)))

	return mux
}
