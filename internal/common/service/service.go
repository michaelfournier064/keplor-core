package service

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/common/email"
	"github.com/KeplorStudios/keplor-core/internal/common/errors"
	tokenport "github.com/KeplorStudios/keplor-core/internal/common/token"
)

// Service aggregates common common functionality such as email and token services.
type Service struct {
	EmailService email.EmailSender
	TokenService tokenport.TokenService
}

// NewService constructs a Service using the provided email sender and token service implementations.
func NewService(emailSender email.EmailSender, tokenService tokenport.TokenService) *Service {
	return &Service{
		EmailService: emailSender,
		TokenService: tokenService,
	}
}

// SendTokenEmail generates a token, formats the template, and sends it via the email service.
func (s *Service) SendTokenEmail(ctx context.Context, userID, userEmail, tokenType, subject, template string, expiresIn time.Duration) error {
	token, err := s.TokenService.GenerateToken(ctx, userID, tokenType, expiresIn)
	if err != nil {
		return errors.NewHTTPError(http.StatusInternalServerError, "send token email: generate token error", err)
	}
	url := fmt.Sprintf("https://%s/%s/%s", os.Getenv("BASE_DOMAIN"), tokenType, token)
	body := fmt.Sprintf(template, url)
	return s.EmailService.SendEmail(userEmail, subject, body)
}

// EmailService abstracts the ability to send emails.
type EmailService interface {
	SendEmail(to, subject, body string) error
}

// SendPlainEmail sends an email without generating a token.
func (s *Service) SendPlainEmail(ctx context.Context, userEmail, subject, template string) error {
	body := fmt.Sprint(template)
	return s.EmailService.SendEmail(userEmail, subject, body)
}
