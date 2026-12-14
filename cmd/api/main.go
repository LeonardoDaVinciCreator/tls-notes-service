package main

import (
	"auth-service/internal/config"
	"auth-service/internal/crypto"
	httpDelivery "auth-service/internal/delivery/http"
	"auth-service/internal/mailer"
	"auth-service/internal/storage"
	"auth-service/internal/usecase"
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()

	if err := crypto.EnsureTLSCert(cfg.CertFile, cfg.KeyFile); err != nil {
		log.Fatalf("Ошибка генерации TLS сертификата: %v", err)
	}

	userRepo := storage.NewMemoryUserRepo()
	otpRepo := storage.NewMemoryOTPRepo()
	noteRepo := storage.NewMemoryNoteRepo()

	emailSender := mailer.NewSMTPMailer(cfg)
	jwtManager := crypto.NewJWTManager(cfg.JWTSecret)

	authUC := usecase.NewAuthUseCase(userRepo, otpRepo, emailSender, jwtManager)
	noteUC := usecase.NewNoteUseCase(noteRepo)

	authHandler := httpDelivery.NewAuthHandler(authUC)
	noteHandler := httpDelivery.NewNoteHandler(noteUC)
	settingsHandler := httpDelivery.NewSettingsHandler(cfg)

	router := httpDelivery.NewRouter(authHandler, noteHandler, settingsHandler, jwtManager)

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPSPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	go func() {
		fmt.Printf("Сервер запущен по TLS: https://localhost:%s\n", cfg.HTTPSPort)
		if err := srv.ListenAndServeTLS(cfg.CertFile, cfg.KeyFile); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка сервера: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	fmt.Println("Сервер остановлен")
}
