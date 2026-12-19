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

	db, err := storage.InitPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Ошибка подключения к PostgreSQL (проверьте docker compose up -d): %v", err)
	}
	defer db.Close()

	userRepo := storage.NewPostgresUserRepo(db)
	noteRepo := storage.NewPostgresNoteRepo(db)
	otpRepo := storage.NewMemoryOTPRepo()

	emailSender := mailer.NewSMTPMailer(cfg, db)
	jwtManager := crypto.NewJWTManager(cfg.JWTSecret)

	authUC := usecase.NewAuthUseCase(userRepo, otpRepo, emailSender, jwtManager)
	noteUC := usecase.NewNoteUseCase(noteRepo)

	authHandler := httpDelivery.NewAuthHandler(authUC)
	noteHandler := httpDelivery.NewNoteHandler(noteUC, emailSender)
	imageHandler := httpDelivery.NewImageHandler(db)
	settingsHandler := httpDelivery.NewSettingsHandler(cfg)
	syncHandler := httpDelivery.NewSyncHandler(db, noteUC, cfg)

	router := httpDelivery.NewRouter(authHandler, noteHandler, imageHandler, settingsHandler, syncHandler, jwtManager)


	srv := &http.Server{
		Addr:         ":" + cfg.HTTPSPort,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  60 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}


	go func() {
		fmt.Printf("Сервер запущен по TLS (БД PostgreSQL подключена): https://localhost:%s\n", cfg.HTTPSPort)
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
