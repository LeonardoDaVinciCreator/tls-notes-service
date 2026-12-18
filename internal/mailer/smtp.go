package mailer

import (
	"auth-service/internal/config"
	"database/sql"
	"encoding/base64"
	"fmt"
	"net/smtp"
	"regexp"
	"strings"
)

type SMTPMailer struct {
	cfg *config.Config
	db *sql.DB
}

func NewSMTPMailer(cfg *config.Config, db *sql.DB) *SMTPMailer {
	return &SMTPMailer{cfg: cfg, db: db}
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

var imgSrcRegex = regexp.MustCompile(`src="(?:attachment:|/images/)([^"]+)"`)

func splitBase64(data []byte) string {
	raw := base64.StdEncoding.EncodeToString(data)
	var b strings.Builder
	for i := 0; i < len(raw); i += 76 {
		end := i + 76
		if end > len(raw) {
			end = len(raw)
		}
		b.WriteString(raw[i:end] + "\r\n")
	}
	return b.String()
}

func (m *SMTPMailer) SendNote(toEmail, title, htmlBody string) error {
	host, port, user, pass := m.cfg.GetSMTP()
	if host == "" {
		fmt.Printf("\n[DEV MAILER] Отправка заметки '%s' на %s\n\n", title, toEmail)
		return nil
	}

	var parts []string
	boundary := "VaultNotesRelatedBoundary"

	styledHTML := imgSrcRegex.ReplaceAllStringFunc(htmlBody, func(match string) string {
		sub := imgSrcRegex.FindStringSubmatch(match)
		if len(sub) != 2 || m.db == nil {
			return match
		}
		imgID := sub[1]

		var contentType string
		var data []byte
		if err := m.db.QueryRow(`SELECT content_type, data FROM images WHERE id = $1`, imgID).Scan(&contentType, &data); err != nil {
			return match
		}

		cid := "att_" + imgID
		part := fmt.Sprintf(
			"--%s\r\nContent-Type: %s; name=\"%s.png\"\r\nContent-Disposition: inline; filename=\"%s.png\"\r\nContent-ID: <%s>\r\nContent-Transfer-Encoding: base64\r\n\r\n%s",
			boundary, contentType, imgID, imgID, cid, splitBase64(data),
		)
		parts = append(parts, part)

		return fmt.Sprintf(`src="cid:%s" style="max-width:100%%;display:block;border-radius:6px;"`, cid)
	})

	cellStyle := "border:1px solid #cbd5e1;padding:8px 12px;"
	thStyle := cellStyle + "background:#f1f5f9;font-weight:600;"

	styledHTML = strings.ReplaceAll(styledHTML, "<table>", `<table border="1" cellpadding="8" cellspacing="0" style="border-collapse:collapse;width:100%;margin:14px 0;font-size:14px;border:1px solid #cbd5e1;">`)
	styledHTML = strings.ReplaceAll(styledHTML, `<th style="`, `<th style="`+thStyle)
	styledHTML = strings.ReplaceAll(styledHTML, `<th>`, `<th style="`+thStyle+`text-align:left;">`)
	styledHTML = strings.ReplaceAll(styledHTML, `<td style="`, `<td style="`+cellStyle)
	styledHTML = strings.ReplaceAll(styledHTML, `<td>`, `<td style="`+cellStyle+`text-align:left;">`)
	styledHTML = strings.ReplaceAll(styledHTML, "<blockquote>", `<blockquote style="border-left:4px solid #3b82f6;background:#eff6ff;padding:8px 14px;margin:12px 0;color:#334155;">`)

	htmlDoc := fmt.Sprintf(
		"<!doctype html><html><body style=\"font-family:system-ui,sans-serif;max-width:680px;margin:0 auto;padding:24px;color:#0f172a;line-height:1.6;\"><h2 style=\"margin-top:0;\">%s</h2><hr style=\"border:0;border-top:1px solid #e2e8f0;\">%s</body></html>",
		title, styledHTML,
	)

	msg := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/related; type=\"text/html\"; boundary=\"%s\"\r\n\r\n--%s\r\nContent-Type: text/html; charset=\"UTF-8\"\r\nContent-Transfer-Encoding: base64\r\n\r\n%s%s--%s--\r\n",
		user, toEmail, title, boundary, boundary, splitBase64([]byte(htmlDoc)), strings.Join(parts, ""), boundary,
	)

	addr := fmt.Sprintf("%s:%s", host, port)
	auth := smtp.PlainAuth("", user, pass, host)
	return smtp.SendMail(addr, auth, user, []string{toEmail}, []byte(msg))
}
