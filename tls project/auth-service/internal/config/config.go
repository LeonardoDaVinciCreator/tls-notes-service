package config

import (
	"log"
	"os"
	"strings"
)

type Config struct {
	HTTPSPort string
	CertFile  string
	KeyFile   string
	JWTSecret string
	SMTPHost  string
	SMTPPort  string
	SMTPUser  string
	SMTPPass  string
}

func Load() *Config {
	loadEnvFile(".env")

	secret := getEnv("JWT_SECRET", "dev-secret-key-at-least-32-chars-long")
	if len(secret) < 16 {
		log.Fatal("JWT_SECRET должен быть не короче 16 символов")
	}

	return &Config{
		HTTPSPort: getEnv("HTTPS_PORT", "8443"),
		CertFile:  getEnv("TLS_CERT", "cert.pem"),
		KeyFile:   getEnv("TLS_KEY", "key.pem"),
		JWTSecret: secret,
		SMTPHost:  getEnv("SMTP_HOST", ""),
		SMTPPort:  getEnv("SMTP_PORT", "587"),
		SMTPUser:  getEnv("SMTP_USER", ""),
		SMTPPass:  getEnv("SMTP_PASS", ""),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func loadEnvFile(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			os.Setenv(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		}
	}
}
