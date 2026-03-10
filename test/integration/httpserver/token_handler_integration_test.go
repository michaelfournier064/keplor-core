package httpserver_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/token"
)

func TestTokenEndpointsIntegration(t *testing.T) {
	t.Run("POST /api/v1/tokens/generate", func(t *testing.T) {
		h := newIntegrationHarness(t)
		user := h.seedUser(t, "generate@example.com", "generate-user", "Password123!", true)
		sessionToken := h.issueTokenForUserID(t, user.ID.String(), "session", time.Hour)

		recorder := h.request(t, http.MethodPost, testAPIBasePath+"/tokens/generate", map[string]interface{}{
			"token_type": "custom-token",
			"expires_in": 3600,
		}, sessionToken)

		response := assertAPISuccess[token.GenerateTokenResponse](t, recorder, http.StatusOK)
		if response.Data.Token == "" {
			t.Fatal("expected generated token to be returned")
		}
		if response.Data.TokenType != "custom-token" {
			t.Fatalf("expected generated token type to match, got %q", response.Data.TokenType)
		}
		if _, err := h.tokenSvc.ValidateToken(context.Background(), response.Data.Token, "custom-token"); err != nil {
			t.Fatalf("expected generated token to be persisted: %v", err)
		}
	})

	t.Run("POST /api/v1/tokens/validate", func(t *testing.T) {
		h := newIntegrationHarness(t)
		user := h.seedUser(t, "validate@example.com", "validate-user", "Password123!", true)
		plainToken := h.issueTokenForUserID(t, user.ID.String(), "custom-token", time.Hour)

		recorder := h.request(t, http.MethodPost, testAPIBasePath+"/tokens/validate", map[string]string{
			"token":      plainToken,
			"token_type": "custom-token",
		}, "")

		response := assertAPISuccess[token.ValidateTokenResponse](t, recorder, http.StatusOK)
		if !response.Data.Valid {
			t.Fatal("expected token validation to succeed")
		}
		if response.Data.UserID != user.ID.String() {
			t.Fatalf("expected token validation to return user %s, got %s", user.ID, response.Data.UserID)
		}
	})

	t.Run("DELETE /api/v1/tokens/delete", func(t *testing.T) {
		h := newIntegrationHarness(t)
		user := h.seedUser(t, "delete-token@example.com", "delete-token-user", "Password123!", true)
		sessionToken := h.issueTokenForUserID(t, user.ID.String(), "session", time.Hour)
		plainToken := h.issueTokenForUserID(t, user.ID.String(), "custom-token", time.Hour)

		recorder := h.request(t, http.MethodDelete, testAPIBasePath+"/tokens/delete", map[string]string{
			"token": plainToken,
		}, sessionToken)

		assertAPISuccess[token.DeleteTokenResponse](t, recorder, http.StatusOK)

		if _, err := h.tokenSvc.ValidateToken(context.Background(), plainToken, "custom-token"); err == nil {
			t.Fatal("expected deleted token to be gone")
		}
	})

	t.Run("DELETE /api/v1/tokens/delete-all", func(t *testing.T) {
		h := newIntegrationHarness(t)
		user := h.seedUser(t, "delete-all@example.com", "delete-all-user", "Password123!", true)
		sessionToken := h.issueTokenForUserID(t, user.ID.String(), "session", time.Hour)
		h.issueTokenForUserID(t, user.ID.String(), "custom-token", time.Hour)

		recorder := h.request(t, http.MethodDelete, testAPIBasePath+"/tokens/delete-all", map[string]string{
			"user_id": user.ID.String(),
		}, sessionToken)

		assertAPISuccess[token.DeleteAllTokensResponse](t, recorder, http.StatusOK)

		if count := h.tokenCountForUser(t, user.ID.String()); count != 0 {
			t.Fatalf("expected all user tokens to be deleted, got %d", count)
		}
	})
}
