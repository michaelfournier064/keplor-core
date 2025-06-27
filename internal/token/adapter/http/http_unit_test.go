package httpadapter

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/common/logger"
	"github.com/KeplorStudios/keplor-core/internal/common/utils"
	"github.com/KeplorStudios/keplor-core/internal/token/port"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTokenService is a mock implementation of the token service
type MockTokenService struct {
	mock.Mock
}

func (m *MockTokenService) GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error) {
	args := m.Called(ctx, userID, tokenType, expiresIn)
	return args.String(0), args.Error(1)
}

func (m *MockTokenService) ValidateToken(ctx context.Context, plainToken, tokenType string) (*port.Token, error) {
	args := m.Called(ctx, plainToken, tokenType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*port.Token), args.Error(1)
}

func (m *MockTokenService) DeleteToken(ctx context.Context, plainToken string) error {
	args := m.Called(ctx, plainToken)
	return args.Error(0)
}

func (m *MockTokenService) DeleteAllTokens(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func TestGenerateToken(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		userID         string
		mockSetup      func(*MockTokenService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "successful token generation",
			requestBody: port.GenerateTokenRequest{
				TokenType: "session",
				ExpiresIn: 3600,
			},
			userID: "test-user-id",
			mockSetup: func(m *MockTokenService) {
				m.On("GenerateToken", mock.Anything, "test-user-id", "session", time.Duration(3600)*time.Second).
					Return("test-token", nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"success": true,
				"data": map[string]interface{}{
					"token":      "test-token",
					"token_type": "session",
				},
			},
		},
		{
			name: "invalid request body",
			requestBody: map[string]interface{}{
				"invalid": "data",
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"success": false,
				"message": "Invalid request body",
			},
		},
		{
			name: "validation error - missing token type",
			requestBody: port.GenerateTokenRequest{
				TokenType: "",
				ExpiresIn: 3600,
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"success": false,
			},
		},
		{
			name: "unauthorized - no user ID in context",
			requestBody: port.GenerateTokenRequest{
				TokenType: "session",
				ExpiresIn: 3600,
			},
			userID:         "",
			expectedStatus: http.StatusUnauthorized,
			expectedBody: map[string]interface{}{
				"success": false,
				"message": "Unauthorized",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockTokenService{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockService)
			}

			handler := NewHTTPHandler(mockService, logger.NewDefaultLogger())

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/tokens/generate", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			// Set user ID in context if provided
			if tt.userID != "" {
				ctx := context.WithValue(req.Context(), utils.MiddlewareContextKey(), tt.userID)
				req = req.WithContext(ctx)
			}

			w := httptest.NewRecorder()
			handler.GenerateToken(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)

			if tt.expectedBody["success"] != nil {
				assert.Equal(t, tt.expectedBody["success"], response["success"])
			}
			if tt.expectedBody["message"] != nil {
				assert.Equal(t, tt.expectedBody["message"], response["message"])
			}
			if tt.expectedBody["data"] != nil {
				assert.NotNil(t, response["data"])
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestValidateToken(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockTokenService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "valid token",
			requestBody: port.ValidateTokenRequest{
				Token:     "test-token",
				TokenType: "session",
			},
			mockSetup: func(m *MockTokenService) {
				token := &port.Token{
					ID:        "token-id",
					UserID:    "user-id",
					Token:     "hashed-token",
					Type:      "session",
					ExpiresAt: time.Now().Add(time.Hour).UnixMilli(),
				}
				m.On("ValidateToken", mock.Anything, "test-token", "session").Return(token, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"success": true,
				"data": map[string]interface{}{
					"valid":      true,
					"user_id":    "user-id",
					"token_type": "session",
				},
			},
		},
		{
			name: "invalid token",
			requestBody: port.ValidateTokenRequest{
				Token:     "invalid-token",
				TokenType: "session",
			},
			mockSetup: func(m *MockTokenService) {
				m.On("ValidateToken", mock.Anything, "invalid-token", "session").Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"success": true,
				"data": map[string]interface{}{
					"valid": false,
				},
			},
		},
		{
			name: "invalid request body",
			requestBody: map[string]interface{}{
				"invalid": "data",
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"success": false,
				"message": "Invalid request body",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockTokenService{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockService)
			}

			handler := NewHTTPHandler(mockService, logger.NewDefaultLogger())

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/tokens/validate", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			handler.ValidateToken(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)

			if tt.expectedBody["success"] != nil {
				assert.Equal(t, tt.expectedBody["success"], response["success"])
			}
			if tt.expectedBody["message"] != nil {
				assert.Equal(t, tt.expectedBody["message"], response["message"])
			}
			if tt.expectedBody["data"] != nil {
				assert.NotNil(t, response["data"])
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestDeleteToken(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockTokenService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "successful token deletion",
			requestBody: port.DeleteTokenRequest{
				Token: "test-token",
			},
			mockSetup: func(m *MockTokenService) {
				m.On("DeleteToken", mock.Anything, "test-token").Return(nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"success": true,
				"data": map[string]interface{}{
					"success": true,
					"message": "Token deleted successfully",
				},
			},
		},
		{
			name: "invalid request body",
			requestBody: map[string]interface{}{
				"invalid": "data",
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"success": false,
				"message": "Invalid request body",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockTokenService{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockService)
			}

			handler := NewHTTPHandler(mockService, logger.NewDefaultLogger())

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("DELETE", "/tokens/delete", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			handler.DeleteToken(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)

			if tt.expectedBody["success"] != nil {
				assert.Equal(t, tt.expectedBody["success"], response["success"])
			}
			if tt.expectedBody["message"] != nil {
				assert.Equal(t, tt.expectedBody["message"], response["message"])
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestDeleteAllTokens(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		userID         string
		mockSetup      func(*MockTokenService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "successful deletion of all tokens",
			requestBody: port.DeleteAllTokensRequest{
				UserID: "test-user-id",
			},
			userID: "test-user-id",
			mockSetup: func(m *MockTokenService) {
				m.On("DeleteAllTokens", mock.Anything, "test-user-id").Return(nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"success": true,
				"data": map[string]interface{}{
					"success": true,
					"message": "All tokens deleted successfully",
				},
			},
		},
		{
			name: "forbidden - trying to delete other user's tokens",
			requestBody: port.DeleteAllTokensRequest{
				UserID: "other-user-id",
			},
			userID:         "test-user-id",
			expectedStatus: http.StatusForbidden,
			expectedBody: map[string]interface{}{
				"success": false,
				"message": "Forbidden: can only delete your own tokens",
			},
		},
		{
			name: "unauthorized - no user ID in context",
			requestBody: port.DeleteAllTokensRequest{
				UserID: "test-user-id",
			},
			userID:         "",
			expectedStatus: http.StatusUnauthorized,
			expectedBody: map[string]interface{}{
				"success": false,
				"message": "Unauthorized",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockTokenService{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockService)
			}

			handler := NewHTTPHandler(mockService, logger.NewDefaultLogger())

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("DELETE", "/tokens/delete-all", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			// Set user ID in context if provided
			if tt.userID != "" {
				ctx := context.WithValue(req.Context(), utils.MiddlewareContextKey(), tt.userID)
				req = req.WithContext(ctx)
			}

			w := httptest.NewRecorder()
			handler.DeleteAllTokens(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)

			if tt.expectedBody["success"] != nil {
				assert.Equal(t, tt.expectedBody["success"], response["success"])
			}
			if tt.expectedBody["message"] != nil {
				assert.Equal(t, tt.expectedBody["message"], response["message"])
			}

			mockService.AssertExpectations(t)
		})
	}
}
