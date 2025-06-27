package email

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/smtp"
	"os"

	"github.com/KeplorStudios/keplor-core/internal/common/errors"
)

// EmailSender sends emails.
type EmailSender interface {
	SendEmail(to, subject, body string) error
}

// SMTPSender implements EmailSender via SMTP.
type SMTPSender struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
	Env      string
}

// NewSMTPSender returns an SMTPSender from env.
func NewSMTPSender() *SMTPSender {
	return &SMTPSender{
		Host:     os.Getenv("SMTP_HOST"),
		Port:     os.Getenv("SMTP_PORT"),
		Username: os.Getenv("SMTP_USER"),
		Password: os.Getenv("SMTP_PASS"),
		From:     os.Getenv("SMTP_FROM"),
		Env:      os.Getenv("ENV"),
	}
}

// SendEmail sends an email via SMTP.
func (s *SMTPSender) SendEmail(to, subject, body string) error {
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", s.From, to, subject, body)
	hostPort := s.Host + ":" + s.Port

	insecure := false
	switch s.Env {
	case "development":
		insecure = true
	case "production":
		insecure = false
	default:
		insecure = false
	}

	tlsconfig := &tls.Config{
		ServerName:         s.Host,
		InsecureSkipVerify: insecure,
	}

	if (s.Env == "production" || s.Env == "prod") && tlsconfig.InsecureSkipVerify {
		return errors.NewHTTPError(http.StatusInternalServerError, "SECURITY: InsecureSkipVerify must not be enabled in production!", nil)
	}

	c, err := smtp.Dial(hostPort)
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "smtp dial error", err)
	}
	defer c.Close()

	if ok, _ := c.Extension("STARTTLS"); ok {
		if err = c.StartTLS(tlsconfig); err != nil {
			return errors.NewHTTPError(http.StatusInternalServerError, "smtp starttls error", err)
		}
	} else {
		if s.Env == "production" || s.Env == "prod" {
			return errors.NewHTTPError(http.StatusInternalServerError, "SMTP server does not support STARTTLS; refusing to send credentials in plain text", nil)
		}
	}
	if s.Env != "development" && s.Env != "dev" && s.Env != "test" {
		if err = c.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return errors.NewHTTPError(http.StatusInternalServerError, "smtp auth error", err)
		}
	}
	if err = c.Mail(s.From); err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "smtp mail error", err)
	}
	if err = c.Rcpt(to); err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "smtp rcpt error", err)
	}
	w, err := c.Data()
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "smtp data error", err)
	}
	_, err = w.Write([]byte(msg))
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "smtp write error", err)
	}
	return w.Close()
}
