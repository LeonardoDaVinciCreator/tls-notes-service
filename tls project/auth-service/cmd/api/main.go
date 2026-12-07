package main

import (
	"auth-service/internal/config"
	"auth-service/internal/crypto"
	httpDelivery "auth-service/internal/delivery/http"
	"auth-service/internal/mailer"
	"auth-service/internal/repository/postgres"
	"auth-service/internal/repository/redis"
	"auth-service/internal/usecase"
	"fmt"
	"log"
	"net/http"
)

func main() {
	cfg := config.Load()

	userRepo := postgres.NewMemoryUserRepo()
	otpRepo := redis.NewMemoryOTPRepo()
	emailSender := mailer.NewSMTPMailer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass)
	jwtManager := crypto.NewJWTManager(cfg.JWTSecret)

	authUC := usecase.NewAuthUseCase(userRepo, otpRepo, emailSender, jwtManager)
	authHandler := httpDelivery.NewAuthHandler(authUC)
	router := httpDelivery.NewRouter(authHandler, jwtManager)

	fmt.Printf("Сервер запущен на http://localhost:%s\n", cfg.HTTPPort)
	log.Fatal(http.ListenAndServe(":"+cfg.HTTPPort, router))
}
