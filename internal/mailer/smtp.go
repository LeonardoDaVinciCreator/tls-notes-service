package mailer

import (
	"auth-service/internal/config"
	"fmt"
	"net/smtp"
)

type SMTPMailer struct {
	cfg *config.Config
}

func NewSMTPMailer(cfg *config.Config) *SMTPMailer {
	return &SMTPMailer{cfg: cfg}
}

func (m *SMTPMailer) SendCode(toEmail, subject, code string) error {
	host, port, user, pass := m.cfg.GetSMTP()
	if host == "" {
		fmt.Printf("\n[DEV MAILER] Код для %s (%s): %s\n\n", toEmail, subject, code)
		return nil
	}

	addr := fmt.Sprintf("%s:%s", host, port)
	auth := smtp.PlainAuth("", user, pass, host)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\nВаш код подтверждения: %s\r\n", user, toEmail, subject, code)

	return smtp.SendMail(addr, auth, user, []string{toEmail}, []byte(msg))
}
