// Rate limiting and abuse protection are handled by middleware.
package httpadapter

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	authapp "github.com/KeplorStudios/keplor-core/internal/auth/app"
	"github.com/KeplorStudios/keplor-core/internal/auth/port"
	"github.com/KeplorStudios/keplor-core/internal/common/dto"
	"github.com/KeplorStudios/keplor-core/internal/common/errors"
	"github.com/KeplorStudios/keplor-core/internal/common/logger"
	"github.com/KeplorStudios/keplor-core/internal/common/utils"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// HTTPHandler handles auth HTTP requests.
type HTTPHandler struct {
	svc       *authapp.Service // Service
	log       logger.Logger    // Logger
	jwtSecret string           // JWT secret
}

// NewHTTPHandlerWithJWT returns a new HTTPHandler.
func NewHTTPHandlerWithJWT(svc *authapp.Service, log logger.Logger, jwtSecret string) *HTTPHandler {
	return &HTTPHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

// NewHTTPHandler is deprecated. Use NewHTTPHandlerWithJWT.
func NewHTTPHandler(svc *authapp.Service, log logger.Logger) *HTTPHandler {
	return &HTTPHandler{svc: svc, log: log, jwtSecret: os.Getenv("JWT_SECRET")}
}

// DeleteAccount deletes a user.
func (h *HTTPHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	var req port.DeleteAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}
	if req.Identifier == "" || req.Password == "" || req.Confirmation == "" {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "identifier, password, and confirmation are required"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}
	user, err := h.svc.Authenticate(r.Context(), req.Identifier, req.Password)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Login failed for %s: %v", req.Identifier, err)
		return
	}
	tokenUserID, ok := r.Context().Value(utils.MiddlewareContextKey()).(string)
	if !ok || tokenUserID == "" || tokenUserID != user.ID.String() {
		w.WriteHeader(http.StatusUnauthorized)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Unauthorized"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}
	expected := "DELETE " + user.Username
	if req.Confirmation != expected {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Confirmation must be: " + expected}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}
	if err := h.svc.DeleteAccount(r.Context(), user.ID); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(dto.Response{Success: true, Message: "Account deleted"}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
}

// UpdateUser updates user information.
func (h *HTTPHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	var req port.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Invalid update user request: %v", err)
		return
	}
	if err := req.Validate(); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Update user validation failed: %v", err)
		return
	}
	userID, ok := r.Context().Value(utils.MiddlewareContextKey()).(string)
	if !ok || userID == "" {
		w.WriteHeader(http.StatusUnauthorized)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Unauthorized"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}
	uuidUserID, err := uuid.Parse(userID)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid user ID"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}
	user, err := h.svc.UpdateUser(r.Context(), uuidUserID, &req)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}
	resp := port.UpdateUserResponse{Success: true, Message: "User updated successfully"}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dto.Response{Success: true, Data: resp}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
	h.log.Info("User updated", "user_id", user.ID)
}

// Register creates a user.
func (h *HTTPHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req port.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}
	if err := req.Validate(); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		return
	}
	user, err := h.svc.Register(r.Context(), &req)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Registration failed: %v", err)
		return
	}
	resp := port.RegisterResponse{Email: user.Email, Username: user.Username}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dto.Response{Success: true, Data: resp}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
	h.log.Info("User registered", "user_id", user.ID)
}

// VerifyEmail verifies a user's email.
func (h *HTTPHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req port.VerifyEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Invalid email verification request: %v", err)
		return
	}
	resp, err := h.svc.VerifyEmail(r.Context(), &req)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Email verification failed: %v", err)
		return
	}
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(dto.Response{Success: true, Data: resp}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
	h.log.Info("Email verified for user", "email", resp.Email)
}

// Login authenticates and returns a JWT.
func (h *HTTPHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req port.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Invalid login request: %v", err)
		return
	}
	if err := req.Validate(); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Login validation failed: %v", err)
		return
	}
	user, err := h.svc.Authenticate(r.Context(), req.Identifier, req.Password)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Login failed for %s: %v", req.Identifier, err)
		return
	}
	if h.jwtSecret == "" {
		w.WriteHeader(http.StatusInternalServerError)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "JWT secret not configured"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("JWT_SECRET not set")
		return
	}
	sessionTok, err := h.svc.GenerateSessionToken(r.Context(), user.ID.String(), 6*time.Hour)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Failed to generate session"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Session token generation failed: %v", err)
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID.String(),
		"email":   user.Email,
		"jti":     sessionTok,
		"exp":     time.Now().Add(6 * time.Hour).Unix(),
	})
	tokenString, err := token.SignedString([]byte(h.jwtSecret))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Failed to generate token"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("JWT generation failed: %v", err)
		return
	}
	resp := port.LoginResponse{Token: tokenString}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dto.Response{Success: true, Data: resp}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
	h.log.Info("User logged in", "user_id", user.ID)
}

// Logout invalidates the session token.
func (h *HTTPHandler) Logout(w http.ResponseWriter, r *http.Request) {
	jti, ok := r.Context().Value(utils.MiddlewareSessionKey()).(string)
	if !ok || jti == "" {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid session"})
		return
	}
	if err := h.svc.DeleteSessionToken(r.Context(), jti); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(dto.Response{Success: false, Message: msg})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(dto.Response{Success: true, Message: "Logged out"})
}

// ForgotPassword starts password reset.
func (h *HTTPHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req port.ForgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Invalid forgot password request: %v", err)
		return
	}
	if err := req.Validate(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(dto.Response{Success: false, Message: "Invalid input"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Forgot password validation failed: %v", err)
		return
	}
	if err := h.svc.ForgotPassword(r.Context(), req.Email); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(port.ForgotPasswordResponse{Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Failed to send reset email: %v", err)
		return
	}
	w.WriteHeader(http.StatusOK)
	h.log.Info("Password reset email sent")
	if err := json.NewEncoder(w).Encode(port.ForgotPasswordResponse{Message: "If the email exists, a reset link will be sent."}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
}

// ResetPassword resets password with a token.
func (h *HTTPHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req port.ResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(port.ResetPasswordResponse{Message: "Invalid request body"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Invalid reset password request: %v", err)
		return
	}
	if err := req.Validate(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(port.ResetPasswordResponse{Message: "Invalid input"}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Reset password validation failed: %v", err)
		return
	}
	if err := h.svc.ResetPassword(r.Context(), req.Token, req.NewPassword); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(port.ResetPasswordResponse{Message: msg}); err != nil {
			h.log.Error("Failed to write response: %v", err)
		}
		h.log.Error("Password reset failed: %v", err)
		return
	}
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(port.ResetPasswordResponse{Message: "If the token is valid, your password has been reset."}); err != nil {
		h.log.Error("Failed to write response: %v", err)
	}
	h.log.Info("Password reset attempted")
}
