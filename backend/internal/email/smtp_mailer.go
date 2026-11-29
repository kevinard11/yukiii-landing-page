package email

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
)

// SMTPMailer menyimpan state yang dibutuhkan fitur smtpmailer.
type SMTPMailer struct {
	host     string
	port     string
	username string
	password string
	from     string
	devMode  bool
}

// NewSMTPMailerFromEnv mengirim email aplikasi.
func NewSMTPMailerFromEnv() *SMTPMailer {
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	return &SMTPMailer{
		host:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
		port:     strings.TrimSpace(port),
		username: os.Getenv("SMTP_USER"),
		password: os.Getenv("SMTP_PASSWORD"),
		from:     strings.TrimSpace(os.Getenv("SMTP_FROM")),
		devMode:  !strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production"),
	}
}

// SendPasswordReset mengirim email aplikasi.
func (m *SMTPMailer) SendPasswordReset(to, resetURL string) error {
	if m.host == "" || m.port == "" || m.from == "" {
		if m.devMode {
			log.Printf("[DEV] Email reset password untuk %s: %s", to, resetURL)
			return nil
		}
		return errors.New("SMTP_HOST, SMTP_PORT, dan SMTP_FROM harus dikonfigurasi")
	}
	fromAddress, err := mail.ParseAddress(m.from)
	if err != nil {
		return fmt.Errorf("SMTP_FROM tidak valid: %w", err)
	}
	toAddress, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("alamat tujuan tidak valid: %w", err)
	}

	var auth smtp.Auth
	if m.username != "" || m.password != "" {
		auth = smtp.PlainAuth("", m.username, m.password, m.host)
	}

	message := strings.Join([]string{
		"To: " + toAddress.Address,
		"From: " + fromAddress.String(),
		"Subject: Reset password KevInside",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		"Gunakan tautan berikut untuk mengatur ulang password Anda:",
		resetURL,
		"",
		"Tautan berlaku selama 1 jam. Jika Anda tidak meminta reset password, abaikan email ini.",
		"",
	}, "\r\n")

	return smtp.SendMail(net.JoinHostPort(m.host, m.port), auth, fromAddress.Address, []string{toAddress.Address}, []byte(message))
}
