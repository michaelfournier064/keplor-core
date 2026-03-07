// Package token provides HTTP handlers for token management operations in the Keplor Core API.
// It includes token generation, validation, deletion, and management endpoints.
//
// The package is organized into the following components:
//   - Handlers: HTTP request handlers for token endpoints
//   - Service: Business logic implementation for token operations
//   - Repository: Data access layer for token persistence
//   - DTOs: Request and response data structures for token operations
//
// Example usage:
//
//	tokenHandler := token.NewHTTPHandler(tokenService, logger)
//	router.Post("/tokens/generate", http.HandlerFunc(tokenHandler.GenerateToken))
//
// Dependencies:
//   - common/api: Request and response handling utilities
//   - common/errors: Error types and validation error handling
//   - common/logger: Application logging interface
//   - common/middleware: Authentication middleware
package token

import (
	"net/http"
	"time"

	"github.com/KeplorStudios/keplor-core/common/api"
	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/common/logger"
	"github.com/KeplorStudios/keplor-core/common/middleware"
	"github.com/KeplorStudios/keplor-core/common/utils"
	"github.com/go-chi/chi/v5"
)

// HTTPHandler handles HTTP requests for token operations.
// It provides endpoints for token generation, validation, and management.
type HTTPHandler struct {
	svc *Service      // Token service for business logic
	log logger.Logger // Application logger for request logging
}

// NewHTTPHandler creates a new token HTTP handler with the given service and logger.
//
// Parameters:
//   - svc: Token service for business logic
//   - log: Application logger for request logging
//
// Returns:
//   - *HTTPHandler: Initialized token HTTP handler
func NewHTTPHandler(svc *Service, log logger.Logger) *HTTPHandler {
	return &HTTPHandler{svc: svc, log: log}
}

// GenerateTokenHandler generates a new token for the authenticated user.
//
// Creates a new token with specified type and expiration duration.
// Returns the generated token with expiration information.
func (h *HTTPHandler) GenerateTokenHandler(w http.ResponseWriter, r *http.Request) {
	var req GenerateTokenRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}
	// Explicit validation for required fields
	if req.TokenType == "" {
		api.WriteValidationError(w, "token_type", "Token type is required", "TOKEN_TYPE_REQUIRED")
		return
	}
	if req.ExpiresIn < 60 || req.ExpiresIn > 31536000 {
		api.WriteValidationError(w, "expires_in", "ExpiresIn must be between 60 and 31536000 seconds", "INVALID_EXPIRES_IN")
		return
	}

	userID, ok := r.Context().Value(middleware.MiddlewareContextKey()).(string)
	if !ok || userID == "" {
		api.WriteAuthorizationError(w, "Invalid or missing authorization", "UNAUTHORIZED")
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Token generation failed - missing authorization",
			"error", "missing userID",
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	token, err := h.svc.GenerateToken(r.Context(), userID, req.TokenType, time.Duration(req.ExpiresIn)*time.Second)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "token", Message: "Failed to generate token", Code: "GENERATION_FAILED"},
		})
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Token generation failed",
			"user_id", userID,
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	response := GenerateTokenResponse{
		Token:     token,
		ExpiresAt: utils.AddDuration(time.Duration(req.ExpiresIn) * time.Second),
		TokenType: req.TokenType,
	}
	api.WriteSuccess(w, http.StatusOK, response, "Token generated successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Token generated successfully",
		"user_id", userID,
		"token_type", req.TokenType,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// ValidateTokenHandler validates a token and returns its details.
//
// Validates token authenticity and returns token metadata.
// Returns token validation status and user information.
func (h *HTTPHandler) ValidateTokenHandler(w http.ResponseWriter, r *http.Request) {
	var req ValidateTokenRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}
	// Explicit validation for required fields
	if req.Token == "" {
		api.WriteValidationError(w, "token", "Token is required", "TOKEN_REQUIRED")
		return
	}
	if req.TokenType == "" {
		api.WriteValidationError(w, "token_type", "Token type is required", "TOKEN_TYPE_REQUIRED")
		return
	}

	token, err := h.svc.ValidateToken(r.Context(), req.Token, req.TokenType)
	if err != nil {
		response := ValidateTokenResponse{Valid: false}
		api.WriteSuccess(w, http.StatusOK, response, "Token validation failed")
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Token validation failed",
			"token_type", req.TokenType,
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	response := ValidateTokenResponse{
		Valid:     true,
		UserID:    token.UserID,
		ExpiresAt: token.ExpiresAt,
		TokenType: token.Type,
	}
	api.WriteSuccess(w, http.StatusOK, response, "Token is valid")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Token validated successfully",
		"token_type", req.TokenType,
		"user_id", token.UserID,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// DeleteTokenHandler deletes a specific token.
//
// Removes a specific token from the system.
// Returns confirmation message on successful deletion.
func (h *HTTPHandler) DeleteTokenHandler(w http.ResponseWriter, r *http.Request) {
	var req DeleteTokenRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}
	// Explicit validation for required fields
	if req.Token == "" {
		api.WriteValidationError(w, "token", "Token is required", "TOKEN_REQUIRED")
		return
	}

	if err := h.svc.DeleteToken(r.Context(), req.Token); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "token", Message: "Failed to delete token", Code: "DELETE_FAILED"},
		})
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Token deletion failed",
			"token", "[REDACTED]",
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	response := DeleteTokenResponse{}
	api.WriteSuccess(w, http.StatusOK, response, "Token deleted successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Token deleted successfully",
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// DeleteAllTokensHandler deletes all tokens for a user (admin operation).
//
// Removes all tokens associated with a specific user.
// Returns confirmation message on successful deletion.
func (h *HTTPHandler) DeleteAllTokensHandler(w http.ResponseWriter, r *http.Request) {
	var req DeleteAllTokensRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}
	// Explicit validation for required fields
	if req.UserID == "" {
		api.WriteValidationError(w, "user_id", "UserID is required", "USER_ID_REQUIRED")
		return
	}

	userID, ok := r.Context().Value(middleware.MiddlewareContextKey()).(string)
	if !ok || userID == "" {
		api.WriteAuthorizationError(w, "Invalid or missing authorization", "UNAUTHORIZED")
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Delete all tokens failed - missing authorization",
			"error", "missing userID",
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	if userID != req.UserID {
		api.WriteAuthorizationError(w, "Can only delete your own tokens", "FORBIDDEN")
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Delete all tokens forbidden",
			"user_id", userID,
			"requested_user_id", "[REDACTED]",
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	if err := h.svc.DeleteAllTokens(r.Context(), req.UserID); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "tokens", Message: "Failed to delete tokens", Code: "DELETE_FAILED"},
		})
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Delete all tokens failed",
			"user_id", "[REDACTED]",
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	response := DeleteAllTokensResponse{}
	api.WriteSuccess(w, http.StatusOK, response, "All tokens deleted successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("All tokens deleted successfully",
		"user_id", req.UserID,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// RegisterRoutes mounts the token domain routes onto the given router.
func (h *HTTPHandler) RegisterRoutes(r chi.Router, requestMiddleware *api.RequestMiddleware, authMiddleware func(http.Handler) http.Handler) {
	// Protected token endpoints (require authentication)
	r.Group(func(r chi.Router) {
		r.Use(requestMiddleware.ValidateContentType)
		r.Use(authMiddleware)
		r.Post("/tokens/generate", http.HandlerFunc(h.GenerateTokenHandler))
		r.Delete("/tokens/delete", http.HandlerFunc(h.DeleteTokenHandler))
		r.Delete("/tokens/delete-all", http.HandlerFunc(h.DeleteAllTokensHandler))
	})

	// Token validation endpoint can remain public (no credentials needed)
	r.Post("/tokens/validate", http.HandlerFunc(h.ValidateTokenHandler))
}
