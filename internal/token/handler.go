package token

import (
	"net/http"
	"time"

	"github.com/KeplorStudios/keplor-core/common/api"
	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/common/logger"
	"github.com/KeplorStudios/keplor-core/common/middleware"
	"github.com/KeplorStudios/keplor-core/common/utils"
)

// HTTPHandler handles token HTTP requests.
type HTTPHandler struct {
	svc *Service
	log logger.Logger
}

// NewTokenHTTPHandler creates a new token HTTP handler.
func NewTokenHTTPHandler(svc *Service, log logger.Logger) *HTTPHandler {
	return &HTTPHandler{svc: svc, log: log}
}

// GenerateToken generates a new token for the authenticated user.
func (h *HTTPHandler) GenerateToken(w http.ResponseWriter, r *http.Request) {
	var req GenerateTokenRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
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

// ValidateToken validates a token and returns its details.
func (h *HTTPHandler) ValidateToken(w http.ResponseWriter, r *http.Request) {
	var req ValidateTokenRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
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

// DeleteToken deletes a specific token.
func (h *HTTPHandler) DeleteToken(w http.ResponseWriter, r *http.Request) {
	var req DeleteTokenRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}

	if err := h.svc.DeleteToken(r.Context(), req.Token); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "token", Message: "Failed to delete token", Code: "DELETE_FAILED"},
		})
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Token deletion failed",
			"token", req.Token,
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	response := DeleteTokenResponse{
		Message: "Token deleted successfully",
	}
	api.WriteSuccess(w, http.StatusOK, response, "Token deleted successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Token deleted successfully",
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// DeleteAllTokens deletes all tokens for a user (admin operation).
func (h *HTTPHandler) DeleteAllTokens(w http.ResponseWriter, r *http.Request) {
	var req DeleteAllTokensRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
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
			"requested_user_id", req.UserID,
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
			"user_id", req.UserID,
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	response := DeleteAllTokensResponse{
		Message: "All tokens deleted successfully",
	}
	api.WriteSuccess(w, http.StatusOK, response, "All tokens deleted successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("All tokens deleted successfully",
		"user_id", req.UserID,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}
