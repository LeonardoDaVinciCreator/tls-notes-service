package config

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
)

type SMTPSettings struct {
	Host string `json:"smtp_host"`
	Port string `json:"smtp_port"`
	User string `json:"smtp_user"`
	Pass string `json:"smtp_pass,omitempty"`
}

type Config struct {
	mu          sync.RWMutex
	HTTPSPort   string
	CertFile    string
	KeyFile     string
	DatabaseURL string
	JWTSecret   string
	SMTPHost    string
	SMTPPort    string
	SMTPUser    string
	SMTPPass    string
}

func Load() *Config {
	loadEnvFile(".env")

	secret := getEnv("JWT_SECRET", "dev-secret-key-at-least-32-chars-long")
	if len(secret) < 16 {
		log.Fatal("JWT_SECRET должен быть не короче 16 символов")
	}

	return &Config{
		HTTPSPort: getEnv("HTTPS_PORT", "8443"),
		CertFile: getEnv("TLS_CERT", "cert.pem"),
		KeyFile: getEnv("TLS_KEY", "key.pem"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://notes_db:notes_db@localhost:5432/notes_db?sslmode=disable"),
		JWTSecret: secret,
		SMTPHost: getEnv("SMTP_HOST", ""),
		SMTPPort: getEnv("SMTP_PORT", "587"),
		SMTPUser: getEnv("SMTP_USER", ""),
		SMTPPass: getEnv("SMTP_PASS", ""),
	}
}

func (c *Config) GetSMTP() (host, port, user, pass string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.SMTPHost, c.SMTPPort, c.SMTPUser, c.SMTPPass
}

func (c *Config) UpdateSMTP(host, port, user, pass string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.SMTPHost = strings.TrimSpace(host)
	if strings.TrimSpace(port) != "" {
		c.SMTPPort = strings.TrimSpace(port)
	}
	c.SMTPUser = strings.TrimSpace(user)
	if pass != "" {
		c.SMTPPass = pass
	}

	content := fmt.Sprintf(
		"HTTPS_PORT=%s\nTLS_CERT=%s\nTLS_KEY=%s\n\nDATABASE_URL=%s\n\nJWT_SECRET=%s\n\nSMTP_HOST=%s\nSMTP_PORT=%s\nSMTP_USER=%s\nSMTP_PASS=%s\n",
		c.HTTPSPort, c.CertFile, c.KeyFile, c.DatabaseURL, c.JWTSecret,
		c.SMTPHost, c.SMTPPort, c.SMTPUser, c.SMTPPass,
	)
	return os.WriteFile(".env", []byte(content), 0600)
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