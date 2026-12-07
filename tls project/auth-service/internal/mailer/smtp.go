package mailer

import (
	"fmt"
	"net/smtp"
)

type SMTPMailer struct {
	host string
	port string
	user string
	pass string
}

func NewSMTPMailer(host, port, user, pass string) *SMTPMailer {
	return &SMTPMailer{host: host, port: port, user: user, pass: pass}
}

func (m *SMTPMailer) SendCode(toEmail, subject, code string) error {
	if m.host == "" {
		fmt.Printf("\n[DEV MAILER] Кому: %s | Тема: %s | Код: %s\n\n", toEmail, subject, code)
		return nil
	}

	addr := fmt.Sprintf("%s:%s", m.host, m.port)
	auth := smtp.PlainAuth("", m.user, m.pass, m.host)

	headers := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=\"UTF-8\"\r\n\r\n",
		m.user, toEmail, subject,
	)
	body := fmt.Sprintf("Ваш код подтверждения: %s\r\n", code)
	msg := []byte(headers + body)

	return smtp.SendMail(addr, auth, m.user, []string{toEmail}, msg)
}
