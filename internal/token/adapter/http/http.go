package httpadapter

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/common/dto"
	"github.com/KeplorStudios/keplor-core/internal/common/errors"
	"github.com/KeplorStudios/keplor-core/internal/common/logger"
	"github.com/KeplorStudios/keplor-core/internal/common/utils"
	tokenapp "github.com/KeplorStudios/keplor-core/internal/token/app"
	"github.com/KeplorStudios/keplor-core/internal/token/port"
)

// HTTPHandler handles token HTTP requests.
type HTTPHandler struct {
	svc tokenapp.Service
	log logger.Logger
}

// NewHTTPHandler returns a new HTTPHandler.
func NewHTTPHandler(svc tokenapp.Service, log logger.Logger) *HTTPHandler {
	return &HTTPHandler{svc: svc, log: log}
}

// GenerateToken generates a new token for the authenticated user.
func (h *HTTPHandler) GenerateToken(w http.ResponseWriter, r *http.Request) {
	var req port.GenerateTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Invalid generate token request: %v", err)
		return
	}

	if err := req.Validate(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Generate token validation failed: %v", err)
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, ok := r.Context().Value(utils.MiddlewareContextKey()).(string)
	if !ok || userID == "" {
		w.WriteHeader(http.StatusUnauthorized)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Unauthorized"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}

	// Generate token
	token, err := h.svc.GenerateToken(r.Context(), userID, req.TokenType, time.Duration(req.ExpiresIn)*time.Second)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Token generation failed: %v", err)
		return
	}

	// Create response
	resp := port.GenerateTokenResponse{
		Token:     token,
		ExpiresAt: time.Now().Add(time.Duration(req.ExpiresIn) * time.Second),
		TokenType: req.TokenType,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dto.Response{Success: true, Data: resp}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
	h.log.Info("Token generated", "user_id", userID, "token_type", req.TokenType)
}

// ValidateToken validates a token and returns its details.
func (h *HTTPHandler) ValidateToken(w http.ResponseWriter, r *http.Request) {
	var req port.ValidateTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Invalid validate token request: %v", err)
		return
	}

	if err := req.Validate(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Validate token validation failed: %v", err)
		return
	}

	// Validate token
	token, err := h.svc.ValidateToken(r.Context(), req.Token, req.TokenType)
	if err != nil {
		// Return success false but don't treat as error since validation can legitimately fail
		resp := port.ValidateTokenResponse{Valid: false}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(dto.Response{Success: true, Data: resp}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}

	// Create response for valid token
	resp := port.ValidateTokenResponse{
		Valid:     true,
		UserID:    token.UserID,
		ExpiresAt: token.ExpiresAtTime(),
		TokenType: token.Type,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dto.Response{Success: true, Data: resp}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
	h.log.Info("Token validated", "token_type", req.TokenType, "user_id", token.UserID)
}

// DeleteToken deletes a specific token.
func (h *HTTPHandler) DeleteToken(w http.ResponseWriter, r *http.Request) {
	var req port.DeleteTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Invalid delete token request: %v", err)
		return
	}

	if err := req.Validate(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Delete token validation failed: %v", err)
		return
	}

	// Delete token
	if err := h.svc.DeleteToken(r.Context(), req.Token); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Token deletion failed: %v", err)
		return
	}

	resp := port.DeleteTokenResponse{
		Success: true,
		Message: "Token deleted successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dto.Response{Success: true, Data: resp}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
	h.log.Info("Token deleted")
}

// DeleteAllTokens deletes all tokens for a user (admin operation).
func (h *HTTPHandler) DeleteAllTokens(w http.ResponseWriter, r *http.Request) {
	var req port.DeleteAllTokensRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Invalid delete all tokens request: %v", err)
		return
	}

	if err := req.Validate(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Delete all tokens validation failed: %v", err)
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, ok := r.Context().Value(utils.MiddlewareContextKey()).(string)
	if !ok || userID == "" {
		w.WriteHeader(http.StatusUnauthorized)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Unauthorized"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}

	// Only allow users to delete their own tokens
	if userID != req.UserID {
		w.WriteHeader(http.StatusForbidden)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Forbidden: can only delete your own tokens"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}

	// Delete all tokens for the user
	if err := h.svc.DeleteAllTokens(r.Context(), req.UserID); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Delete all tokens failed: %v", err)
		return
	}

	resp := port.DeleteAllTokensResponse{
		Success: true,
		Message: "All tokens deleted successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dto.Response{Success: true, Data: resp}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
	h.log.Info("All tokens deleted for user", "user_id", req.UserID)
}
