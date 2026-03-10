package httpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/KeplorStudios/keplor-core/common/api"
	"github.com/KeplorStudios/keplor-core/common/database"
	"github.com/KeplorStudios/keplor-core/internal/auth"
	"github.com/KeplorStudios/keplor-core/internal/email"
	"github.com/KeplorStudios/keplor-core/internal/health"
	"github.com/KeplorStudios/keplor-core/internal/httpserver"
	keplorMiddleware "github.com/KeplorStudios/keplor-core/internal/middleware"
	"github.com/KeplorStudios/keplor-core/internal/token"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const testAPIBasePath = "/api/v1"

var (
	integrationDB     *gorm.DB
	integrationDBOnce sync.Once
	integrationDBErr  error
)

type integrationHarness struct {
	db       *gorm.DB
	router   http.Handler
	userRepo auth.UserRepository
	tokenSvc token.TokenService
}

type noopLogger struct{}

func (noopLogger) Info(string, ...interface{})            {}
func (noopLogger) Error(string, ...interface{})           {}
func (noopLogger) LogError(string, error, ...interface{}) {}

func newIntegrationHarness(t *testing.T) *integrationHarness {
	t.Helper()

	baseDB := openIntegrationDatabase(t)
	tx := baseDB.Begin()
	if tx.Error != nil {
		t.Fatalf("failed to start test transaction: %v", tx.Error)
	}
	t.Cleanup(func() {
		if err := tx.Rollback().Error; err != nil && err != gorm.ErrInvalidTransaction {
			t.Errorf("failed to roll back test transaction: %v", err)
		}
	})

	log := noopLogger{}
	userRepo := auth.NewUserRepository(tx)
	tokenRepo := token.NewTokenRepository(tx)
	tokenSvc := token.NewService(tokenRepo)
	outboxRepo := email.NewOutboxRepository(tx)
	emailSvc := email.NewEmailService(email.NewSMTPSender(), tokenSvc, outboxRepo)
	authSvc := auth.NewAuthService(userRepo, emailSvc, tokenSvc)

	router := chi.NewRouter()
	router.Use(chiMiddleware.RequestID)
	router.Use(chiMiddleware.RealIP)
	router.Use(chiMiddleware.Recoverer)
	router.Use(keplorMiddleware.CORS)

	requestMiddleware := api.NewRequestMiddleware()
	authMiddleware := token.NewAuthMiddleware(tokenSvc, log)

	httpserver.RegisterRoutes(
		router,
		health.NewHTTPHandler(tx, log),
		auth.NewHTTPHandler(authSvc, log),
		token.NewHTTPHandler(tokenSvc, log),
		requestMiddleware,
		authMiddleware,
	)

	return &integrationHarness{
		db:       tx,
		router:   router,
		userRepo: userRepo,
		tokenSvc: tokenSvc,
	}
}

func openIntegrationDatabase(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run integration tests")
	}

	integrationDBOnce.Do(func() {
		_ = os.Setenv("BASE_DOMAIN", "http://example.com")

		integrationDB, integrationDBErr = gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
		if integrationDBErr != nil {
			return
		}

		integrationDBErr = integrationDB.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto").Error
		if integrationDBErr != nil {
			return
		}

		integrationDBErr = database.RunMigrations(
			integrationDB,
			&auth.User{},
			&token.Token{},
			&email.OutboxEmail{},
		)
	})

	if integrationDBErr != nil {
		t.Fatalf("failed to initialize integration database: %v", integrationDBErr)
	}

	return integrationDB
}

func (h *integrationHarness) request(t *testing.T, method, path string, body interface{}, bearerToken string) *httptest.ResponseRecorder {
	t.Helper()

	var requestBody *bytes.Reader
	if body == nil {
		requestBody = bytes.NewReader(nil)
	} else {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal request body: %v", err)
		}
		requestBody = bytes.NewReader(payload)
	}

	req := httptest.NewRequest(method, path, requestBody)
	req.RemoteAddr = "127.0.0.1:12345"
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+bearerToken)
	}

	recorder := httptest.NewRecorder()
	h.router.ServeHTTP(recorder, req)
	return recorder
}

func (h *integrationHarness) registerUser(t *testing.T, emailAddress, username, password string) {
	t.Helper()

	recorder := h.request(t, http.MethodPost, testAPIBasePath+"/auth/register", map[string]string{
		"email":    emailAddress,
		"username": username,
		"password": password,
	}, "")
	assertAPISuccess[auth.RegisterResponse](t, recorder, http.StatusOK)
}

func (h *integrationHarness) seedUser(t *testing.T, emailAddress, username, password string, verified bool) *auth.User {
	t.Helper()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash seed password: %v", err)
	}

	user := &auth.User{
		ID:            uuid.New(),
		Email:         emailAddress,
		Username:      username,
		Password:      string(hashedPassword),
		EmailVerified: verified,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	if err := h.userRepo.Create(context.Background(), user); err != nil {
		t.Fatalf("failed to seed user: %v", err)
	}

	return user
}

func (h *integrationHarness) issueToken(t *testing.T, emailAddress, tokenType string, expiresIn time.Duration) string {
	t.Helper()

	user := h.mustFindUserByEmail(t, emailAddress)
	return h.issueTokenForUserID(t, user.ID.String(), tokenType, expiresIn)
}

func (h *integrationHarness) issueTokenForUserID(t *testing.T, userID, tokenType string, expiresIn time.Duration) string {
	t.Helper()

	plainToken, err := h.tokenSvc.GenerateToken(context.Background(), userID, tokenType, expiresIn)
	if err != nil {
		t.Fatalf("failed to generate %s token: %v", tokenType, err)
	}

	return plainToken
}

func (h *integrationHarness) mustFindUserByEmail(t *testing.T, emailAddress string) *auth.User {
	t.Helper()

	var user auth.User
	if err := h.db.WithContext(context.Background()).Where("email = ?", emailAddress).First(&user).Error; err != nil {
		t.Fatalf("failed to find user %q: %v", emailAddress, err)
	}
	return &user
}

func (h *integrationHarness) userExists(t *testing.T, emailAddress string) bool {
	t.Helper()

	var count int64
	if err := h.db.WithContext(context.Background()).Model(&auth.User{}).Where("email = ?", emailAddress).Count(&count).Error; err != nil {
		t.Fatalf("failed to count user rows for %q: %v", emailAddress, err)
	}
	return count > 0
}

func (h *integrationHarness) tokenCountForUser(t *testing.T, userID string) int64 {
	t.Helper()

	var count int64
	if err := h.db.WithContext(context.Background()).Model(&token.Token{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		t.Fatalf("failed to count tokens for user %q: %v", userID, err)
	}
	return count
}

func (h *integrationHarness) outboxEmailsTo(t *testing.T, recipient string) []email.OutboxEmail {
	t.Helper()

	var messages []email.OutboxEmail
	if err := h.db.WithContext(context.Background()).Where("to_address = ?", recipient).Order("id").Find(&messages).Error; err != nil {
		t.Fatalf("failed to load outbox messages for %q: %v", recipient, err)
	}
	return messages
}

func (h *integrationHarness) mustExtractOutboxToken(t *testing.T, recipient, tokenType string) string {
	t.Helper()

	messages := h.outboxEmailsTo(t, recipient)
	for i := len(messages) - 1; i >= 0; i-- {
		if tokenValue, ok := extractToken(messages[i].Body, tokenType); ok {
			return tokenValue
		}
	}

	t.Fatalf("failed to find %s token in outbox for %q", tokenType, recipient)
	return ""
}

func extractToken(body, tokenType string) (string, bool) {
	marker := "/auth/" + tokenType + "/"
	start := bytes.Index([]byte(body), []byte(marker))
	if start == -1 {
		return "", false
	}

	tokenStart := start + len(marker)
	tokenEnd := tokenStart
	for tokenEnd < len(body) {
		ch := body[tokenEnd]
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
			break
		}
		tokenEnd++
	}
	if tokenEnd == tokenStart {
		return "", false
	}

	return body[tokenStart:tokenEnd], true
}

func assertAPISuccess[T any](t *testing.T, recorder *httptest.ResponseRecorder, expectedStatus int) api.APIResponse[T] {
	t.Helper()

	requireStatus(t, recorder, expectedStatus)
	response := decodeAPIResponse[T](t, recorder)
	if !response.Success {
		t.Fatalf("expected success response, got body: %s", recorder.Body.String())
	}
	return response
}

func requireStatus(t *testing.T, recorder *httptest.ResponseRecorder, expectedStatus int) {
	t.Helper()

	if recorder.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d: %s", expectedStatus, recorder.Code, recorder.Body.String())
	}
}

func decodeAPIResponse[T any](t *testing.T, recorder *httptest.ResponseRecorder) api.APIResponse[T] {
	t.Helper()

	var response api.APIResponse[T]
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response body %q: %v", recorder.Body.String(), err)
	}
	return response
}
