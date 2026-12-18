package mailer

import (
	"auth-service/internal/config"
	"fmt"
	"strings"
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

func (m *SMTPMailer) SendNote(toEmail, title, htmlBody string) error {
	host, port, user, pass := m.cfg.GetSMTP()
	if host == "" {
		fmt.Printf("\n[DEV MAILER] Отправка заметки '%s' на %s\n\n", title, toEmail)
		return nil
	}

	cellStyle := "border:1px solid #cbd5e1;padding:8px 12px;"
	thStyle := cellStyle + "background:#f1f5f9;font-weight:600;"

	styledHTML := strings.ReplaceAll(htmlBody, "<table>", `<table border="1" cellpadding="8" cellspacing="0" style="border-collapse:collapse;width:100%;margin:14px 0;font-size:14px;border:1px solid #cbd5e1;">`)
	styledHTML = strings.ReplaceAll(styledHTML, `<th style="`, `<th style="`+thStyle)
	styledHTML = strings.ReplaceAll(styledHTML, `<th>`, `<th style="`+thStyle+`text-align:left;">`)
	styledHTML = strings.ReplaceAll(styledHTML, `<td style="`, `<td style="`+cellStyle)
	styledHTML = strings.ReplaceAll(styledHTML, `<td>`, `<td style="`+cellStyle+`text-align:left;">`)
	styledHTML = strings.ReplaceAll(styledHTML, "<blockquote>", `<blockquote style="border-left:4px solid #3b82f6;background:#eff6ff;padding:8px 14px;margin:12px 0;color:#334155;">`)

	addr := fmt.Sprintf("%s:%s", host, port)
	auth := smtp.PlainAuth("", user, pass, host)

	headers := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: Заметка VaultNotes: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n",
		user, toEmail, title,
	)
		body := fmt.Sprintf(
		"<div style=\"font-family:system-ui,sans-serif;max-width:680px;margin:0 auto;padding:24px;border:1px solid #e2e8f0;border-radius:12px;color:#0f172a;line-height:1.6;\"><h2 style=\"margin-top:0;\">%s</h2><hr style=\"border:0;border-top:1px solid #e2e8f0;\">%s</div>",
		title, styledHTML,
	)

	return smtp.SendMail(addr, auth, user, []string{toEmail}, []byte(headers+body))
}
