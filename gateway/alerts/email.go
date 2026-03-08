package alerts

import (
	"fmt"
	"net/smtp"
	"strings"

	"github.com/sentinel/gateway/config"
)

// SendEmail sends a plain-text alert email via SMTP (Gmail compatible).
func SendEmail(cfg *config.Config, subject, body string) error {
	if cfg.SMTPFrom == "" || cfg.SMTPUsername == "" {
		return fmt.Errorf("SMTP not configured")
	}

	auth := smtp.PlainAuth("", cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPHost)
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)

	msg := strings.Join([]string{
		"From: " + cfg.SMTPFrom,
		"To: " + cfg.SMTPFrom, // alert recipient = sender account for MVP
		"Subject: " + subject,
		"MIME-version: 1.0",
		"Content-Type: text/plain; charset=\"UTF-8\"",
		"",
		body,
	}, "\r\n")

	return smtp.SendMail(addr, auth, cfg.SMTPFrom, []string{cfg.SMTPFrom}, []byte(msg))
}
