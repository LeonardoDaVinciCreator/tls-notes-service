package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
)

type AppSettings struct {
	Host string `json:"smtp_host"`
	Port string `json:"smtp_port"`
	User string `json:"smtp_user"`
	Pass string `json:"smtp_pass,omitempty"`
	GitURL string `json:"git_url"`
	GitToken string `json:"git_token,omitempty"`
	YaDiskToken string `json:"yadisk_token,omitempty"`
	YaDiskFolder string `json:"yadisk_folder"`
}

type Config struct {
	mu sync.RWMutex
	HTTPSPort string
	CertFile string
	KeyFile string
	DatabaseURL string
	JWTSecret string
	JWTTTLMinutes int
	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string
	GitURL string
	GitToken string
	YaDiskToken string
	YaDiskFolder string
}

func Load() *Config {
	loadEnvFile(".env")

	secret := getEnv("JWT_SECRET", "dev-secret-key-at-least-32-chars-long")
	if len(secret) < 16 {
		log.Fatal("JWT_SECRET должен быть не короче 16 символов")
	}

	ttl, err := strconv.Atoi(getEnv("JWT_TTL_MINUTES", "60"))
	if err != nil || ttl <= 0 {
		ttl = 60
	}

	return &Config{
		HTTPSPort: getEnv("HTTPS_PORT", "8443"),
		CertFile: getEnv("TLS_CERT", "cert.pem"),
		KeyFile: getEnv("TLS_KEY", "key.pem"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://notes_db:notes_db@localhost:5433/notes_db?sslmode=disable"),
		JWTSecret: secret,
		JWTTTLMinutes: ttl,
		SMTPHost: getEnv("SMTP_HOST", ""),
		SMTPPort: getEnv("SMTP_PORT", "587"),
		SMTPUser: getEnv("SMTP_USER", ""),
		SMTPPass: getEnv("SMTP_PASS", ""),
		GitURL: getEnv("GIT_URL", ""),
		GitToken: getEnv("GIT_TOKEN", ""),
		YaDiskToken: getEnv("YADISK_TOKEN", ""),
		YaDiskFolder:  getEnv("YADISK_FOLDER", "VaultNotes"),
	}
}

func (c *Config) GetSMTP() (host, port, user, pass string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.SMTPHost, c.SMTPPort, c.SMTPUser, c.SMTPPass
}

func (c *Config) GetSync() (gitURL, gitToken, ydToken, ydFolder string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.GitURL, c.GitToken, c.YaDiskToken, c.YaDiskFolder
}

func (c *Config) UpdateAll(s AppSettings) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.SMTPHost = strings.TrimSpace(s.Host)
	if strings.TrimSpace(s.Port) != "" {
		c.SMTPPort = strings.TrimSpace(s.Port)
	}
	c.SMTPUser = strings.TrimSpace(s.User)
	if s.Pass != "" {
		c.SMTPPass = s.Pass
	}

	c.GitURL = strings.TrimSpace(s.GitURL)
	if s.GitToken != "" {
		c.GitToken = strings.TrimSpace(s.GitToken)
	}
	if s.YaDiskToken != "" {
		c.YaDiskToken = strings.TrimSpace(s.YaDiskToken)
	}
	if strings.TrimSpace(s.YaDiskFolder) != "" {
		c.YaDiskFolder = strings.TrimSpace(s.YaDiskFolder)
	}

	content := fmt.Sprintf(
		"HTTPS_PORT=%s\nTLS_CERT=%s\nTLS_KEY=%s\n\nDATABASE_URL=%s\n\nJWT_SECRET=%s\nJWT_TTL_MINUTES=%d\n\nSMTP_HOST=%s\nSMTP_PORT=%s\nSMTP_USER=%s\nSMTP_PASS=%s\n\nGIT_URL=%s\nGIT_TOKEN=%s\nYADISK_TOKEN=%s\nYADISK_FOLDER=%s\n",
		c.HTTPSPort, c.CertFile, c.KeyFile, c.DatabaseURL, c.JWTSecret, c.JWTTTLMinutes,
		c.SMTPHost, c.SMTPPort, c.SMTPUser, c.SMTPPass,
		c.GitURL, c.GitToken, c.YaDiskToken, c.YaDiskFolder,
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
