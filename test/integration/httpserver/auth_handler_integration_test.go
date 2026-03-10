package httpserver_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

func TestAuthEndpointsIntegration(t *testing.T) {
	t.Run("POST /api/v1/auth/register", func(t *testing.T) {
		h := newIntegrationHarness(t)

		recorder := h.request(t, http.MethodPost, testAPIBasePath+"/auth/register", map[string]string{
			"email":    "register@example.com",
			"username": "register-user",
			"password": "Password123!",
		}, "")

		response := assertAPISuccess[auth.RegisterResponse](t, recorder, http.StatusOK)
		if response.Data.Email != "register@example.com" {
			t.Fatalf("expected registered email to match, got %q", response.Data.Email)
		}
		if response.Data.Username != "register-user" {
			t.Fatalf("expected registered username to match, got %q", response.Data.Username)
		}

		user := h.mustFindUserByEmail(t, "register@example.com")
		if user.EmailVerified {
			t.Fatal("expected new user to start unverified")
		}

		queuedEmails := h.outboxEmailsTo(t, "register@example.com")
		if len(queuedEmails) != 2 {
			t.Fatalf("expected welcome and verification emails to be queued, got %d", len(queuedEmails))
		}

		verificationToken := h.mustExtractOutboxToken(t, "register@example.com", "email-verification")
		if _, err := h.tokenSvc.ValidateToken(context.Background(), verificationToken, "email-verification"); err != nil {
			t.Fatalf("expected email verification token to be valid: %v", err)
		}
	})

	t.Run("POST /api/v1/auth/email-verification/{token}", func(t *testing.T) {
		h := newIntegrationHarness(t)
		h.registerUser(t, "verify@example.com", "verify-user", "Password123!")
		verificationToken := h.mustExtractOutboxToken(t, "verify@example.com", "email-verification")

		recorder := h.request(t, http.MethodPost, testAPIBasePath+"/auth/email-verification/"+verificationToken, nil, "")
		response := assertAPISuccess[auth.VerifyEmailResponse](t, recorder, http.StatusOK)

		if !response.Data.EmailVerified {
			t.Fatal("expected verified response to mark the email as verified")
		}
		user := h.mustFindUserByEmail(t, "verify@example.com")
		if !user.EmailVerified {
			t.Fatal("expected user row to be marked verified")
		}
		if _, err := h.tokenSvc.ValidateToken(context.Background(), verificationToken, "email-verification"); err == nil {
			t.Fatal("expected used verification token to be deleted")
		}
	})

	t.Run("POST /api/v1/auth/login", func(t *testing.T) {
		h := newIntegrationHarness(t)
		user := h.seedUser(t, "login@example.com", "login-user", "Password123!", true)

		recorder := h.request(t, http.MethodPost, testAPIBasePath+"/auth/login", map[string]string{
			"identifier": user.Email,
			"password":   "Password123!",
		}, "")

		response := assertAPISuccess[auth.LoginResponse](t, recorder, http.StatusOK)
		if response.Data.Token == "" {
			t.Fatal("expected login to return a session token")
		}
		if response.Data.User.ID != user.ID {
			t.Fatalf("expected login response to return user %s, got %s", user.ID, response.Data.User.ID)
		}
		if _, err := h.tokenSvc.ValidateToken(context.Background(), response.Data.Token, "session"); err != nil {
			t.Fatalf("expected returned session token to be persisted: %v", err)
		}
	})

	t.Run("POST /api/v1/auth/forgot-password", func(t *testing.T) {
		h := newIntegrationHarness(t)
		h.seedUser(t, "forgot@example.com", "forgot-user", "Password123!", true)

		recorder := h.request(t, http.MethodPost, testAPIBasePath+"/auth/forgot-password", map[string]string{
			"email": "forgot@example.com",
		}, "")

		assertAPISuccess[auth.ForgotPasswordResponse](t, recorder, http.StatusOK)

		resetToken := h.mustExtractOutboxToken(t, "forgot@example.com", "password-reset")
		if _, err := h.tokenSvc.ValidateToken(context.Background(), resetToken, "password-reset"); err != nil {
			t.Fatalf("expected password reset token to be valid: %v", err)
		}
	})

	t.Run("POST /api/v1/auth/password-reset", func(t *testing.T) {
		h := newIntegrationHarness(t)
		h.seedUser(t, "reset-body@example.com", "reset-body-user", "Password123!", true)
		resetToken := h.issueToken(t, "reset-body@example.com", "password-reset", time.Hour)

		recorder := h.request(t, http.MethodPost, testAPIBasePath+"/auth/password-reset", map[string]string{
			"token":        resetToken,
			"new_password": "EvenBetter123!",
		}, "")

		assertAPISuccess[auth.ResetPasswordResponse](t, recorder, http.StatusOK)

		updatedUser := h.mustFindUserByEmail(t, "reset-body@example.com")
		if err := bcrypt.CompareHashAndPassword([]byte(updatedUser.Password), []byte("EvenBetter123!")); err != nil {
			t.Fatalf("expected password hash to be updated: %v", err)
		}
		if _, err := h.tokenSvc.ValidateToken(context.Background(), resetToken, "password-reset"); err == nil {
			t.Fatal("expected password reset token to be deleted after use")
		}
	})

	t.Run("POST /api/v1/auth/password-reset/{token}", func(t *testing.T) {
		h := newIntegrationHarness(t)
		h.seedUser(t, "reset-path@example.com", "reset-path-user", "Password123!", true)
		resetToken := h.issueToken(t, "reset-path@example.com", "password-reset", time.Hour)

		recorder := h.request(t, http.MethodPost, testAPIBasePath+"/auth/password-reset/"+resetToken, map[string]string{
			"new_password": "AnotherPass123!",
		}, "")

		assertAPISuccess[auth.ResetPasswordResponse](t, recorder, http.StatusOK)

		updatedUser := h.mustFindUserByEmail(t, "reset-path@example.com")
		if err := bcrypt.CompareHashAndPassword([]byte(updatedUser.Password), []byte("AnotherPass123!")); err != nil {
			t.Fatalf("expected password hash to be updated from path reset: %v", err)
		}
	})

	t.Run("POST /api/v1/auth/contact", func(t *testing.T) {
		h := newIntegrationHarness(t)

		recorder := h.request(t, http.MethodPost, testAPIBasePath+"/auth/contact", map[string]string{
			"name":    "Taylor",
			"email":   "contact@example.com",
			"subject": "Hello",
			"body":    "Need some help.",
		}, "")

		assertAPISuccess[interface{}](t, recorder, http.StatusOK)

		supportEmails := h.outboxEmailsTo(t, "social@keplorstudios.com")
		if len(supportEmails) != 1 {
			t.Fatalf("expected one support email to be queued, got %d", len(supportEmails))
		}
		autoReplies := h.outboxEmailsTo(t, "contact@example.com")
		if len(autoReplies) != 1 {
			t.Fatalf("expected one auto-reply to be queued, got %d", len(autoReplies))
		}
	})

	t.Run("PUT /api/v1/auth/update-user", func(t *testing.T) {
		h := newIntegrationHarness(t)
		user := h.seedUser(t, "update@example.com", "update-user", "Password123!", true)
		sessionToken := h.issueTokenForUserID(t, user.ID.String(), "session", time.Hour)

		recorder := h.request(t, http.MethodPut, testAPIBasePath+"/auth/update-user", map[string]string{
			"email":    "updated@example.com",
			"username": "updated-user",
		}, sessionToken)

		response := assertAPISuccess[auth.UpdateUserResponse](t, recorder, http.StatusOK)
		if response.Data.User.Email != "updated@example.com" {
			t.Fatalf("expected updated email, got %q", response.Data.User.Email)
		}
		if response.Data.User.Username != "updated-user" {
			t.Fatalf("expected updated username, got %q", response.Data.User.Username)
		}

		updatedUser := h.mustFindUserByEmail(t, "updated@example.com")
		if updatedUser.EmailVerified {
			t.Fatal("expected updated email to require reverification")
		}
		if h.userExists(t, "update@example.com") {
			t.Fatal("expected original email address to be replaced")
		}
		verificationToken := h.mustExtractOutboxToken(t, "updated@example.com", "email-verification")
		if _, err := h.tokenSvc.ValidateToken(context.Background(), verificationToken, "email-verification"); err != nil {
			t.Fatalf("expected update-user to queue a valid verification token: %v", err)
		}
	})

	t.Run("POST /api/v1/auth/logout", func(t *testing.T) {
		h := newIntegrationHarness(t)
		user := h.seedUser(t, "logout@example.com", "logout-user", "Password123!", true)
		sessionToken := h.issueTokenForUserID(t, user.ID.String(), "session", time.Hour)

		recorder := h.request(t, http.MethodPost, testAPIBasePath+"/auth/logout", nil, sessionToken)
		assertAPISuccess[interface{}](t, recorder, http.StatusOK)

		if _, err := h.tokenSvc.ValidateToken(context.Background(), sessionToken, "session"); err == nil {
			t.Fatal("expected logout to invalidate the session token")
		}
	})

	t.Run("DELETE /api/v1/auth/delete-account", func(t *testing.T) {
		h := newIntegrationHarness(t)
		user := h.seedUser(t, "delete@example.com", "delete-user", "Password123!", true)
		sessionToken := h.issueTokenForUserID(t, user.ID.String(), "session", time.Hour)
		h.issueTokenForUserID(t, user.ID.String(), "password-reset", time.Hour)

		recorder := h.request(t, http.MethodDelete, testAPIBasePath+"/auth/delete-account", map[string]string{
			"identifier":   user.Email,
			"password":     "Password123!",
			"confirmation": "DELETE delete-user",
		}, sessionToken)

		assertAPISuccess[interface{}](t, recorder, http.StatusOK)

		if h.userExists(t, "delete@example.com") {
			t.Fatal("expected user to be deleted")
		}
		if count := h.tokenCountForUser(t, user.ID.String()); count != 0 {
			t.Fatalf("expected all user tokens to be deleted, got %d", count)
		}
	})
}
