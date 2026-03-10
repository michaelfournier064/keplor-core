// Package auth provides HTTP handlers for user authentication and account management.
// It includes registration, login, email verification, password reset, and account management endpoints.
package auth

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/KeplorStudios/keplor-core/common/api"
	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/common/logger"
	"github.com/KeplorStudios/keplor-core/common/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// HTTPHandler handles HTTP requests for authentication and user management.
// It provides endpoints for user registration, login, email verification, and account management.
type HTTPHandler struct {
	svc *Service      // Business logic service
	log logger.Logger // Application logger
}

// SendContactEmailRequest defines the payload for sending a contact email.
type SendContactEmailRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// NewHTTPHandler creates a new HTTPHandler.
//
// Parameters:
//   - svc: Authentication service for business logic
//   - log: Application logger for request logging
//
// Returns:
//   - *HTTPHandler: Initialized HTTP handler
func NewHTTPHandler(svc *Service, log logger.Logger) *HTTPHandler {
	return &HTTPHandler{svc: svc, log: log}
}

// DeleteAccountHandler handles HTTP requests to delete a user account.
//
// Requires authentication and a confirmation string to prevent accidental deletions.
// Returns success message on account deletion.
func (h *HTTPHandler) DeleteAccountHandler(w http.ResponseWriter, r *http.Request) {
	var req DeleteAccountRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}
	// Explicit validation for required fields
	if req.Identifier == "" {
		api.WriteValidationError(w, "identifier", "Identifier is required", "IDENTIFIER_REQUIRED")
		return
	}
	if req.Password == "" {
		api.WriteValidationError(w, "password", "Password is required", "PASSWORD_REQUIRED")
		return
	}
	if req.Confirmation == "" {
		api.WriteValidationError(w, "confirmation", "Confirmation is required", "CONFIRMATION_REQUIRED")
		return
	}

	// Authenticate user before allowing account deletion
	user, err := h.svc.Authenticate(r.Context(), req.Identifier, req.Password)
	if err != nil {
		_, msg := errors.ToHTTPResponse(err)
		api.WriteAuthenticationError(w, msg, "AUTHENTICATION_FAILED")
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Account deletion failed - authentication error",
			"identifier", "[REDACTED]",
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	// Verify that the authenticated user matches the token
	tokenUserID, ok := r.Context().Value(middleware.MiddlewareContextKey()).(string)
	if !ok || tokenUserID == "" || tokenUserID != user.ID.String() {
		api.WriteAuthorizationError(w, "Invalid or missing authorization", "UNAUTHORIZED")
		return
	}

	// Require explicit confirmation to prevent accidental deletions
	expectedConfirmation := "DELETE " + user.Username
	if req.Confirmation != expectedConfirmation {
		api.WriteValidationError(w, "confirmation", "Confirmation must be: "+expectedConfirmation, "INVALID_CONFIRMATION")
		return
	}

	// Perform account deletion
	if err := h.svc.DeleteAccount(r.Context(), user.ID); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "account", Message: "Failed to delete account", Code: "DELETE_FAILED"},
		})
		return
	}

	api.WriteSuccess[interface{}](w, http.StatusOK, nil, "Account deleted successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Account deleted successfully",
		"user_id", user.ID,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// UpdateUserHandler handles HTTP requests to update user information.
//
// Allows users to update their email and username while maintaining data integrity.
// Returns updated user information on success.
func (h *HTTPHandler) UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	var req UpdateUserRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}

	// Extract user ID from JWT token
	userID, ok := r.Context().Value(middleware.MiddlewareContextKey()).(string)
	if !ok || userID == "" {
		api.WriteAuthorizationError(w, "Invalid or missing authorization", "UNAUTHORIZED")
		return
	}

	// Parse user ID from string to UUID
	uuidUserID, err := uuid.Parse(userID)
	if err != nil {
		api.WriteValidationError(w, "user_id", "Invalid user ID format", "INVALID_USER_ID")
		return
	}

	// Update user information
	user, err := h.svc.UpdateUser(r.Context(), uuidUserID, &req)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "update", Message: "Failed to update user", Code: "UPDATE_FAILED"},
		})
		return
	}

	response := UpdateUserResponse{
		User: UserResponse{
			ID:       user.ID,
			Email:    user.Email,
			Username: user.Username,
		},
	}
	api.WriteSuccess(w, http.StatusOK, response, "User updated successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("User information updated",
		"user_id", user.ID,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// RegisterHandler handles HTTP requests to create new user accounts.
//
// Validates user input, creates the account, and sends a verification email.
// Returns user registration confirmation.
func (h *HTTPHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}
	// Explicit validation for required fields
	if req.Email == "" {
		api.WriteValidationError(w, "email", "Email is required", "EMAIL_REQUIRED")
		return
	}
	if req.Username == "" {
		api.WriteValidationError(w, "username", "Username is required", "USERNAME_REQUIRED")
		return
	}
	if req.Password == "" {
		api.WriteValidationError(w, "password", "Password is required", "PASSWORD_REQUIRED")
		return
	}

	// Create new user account
	user, err := h.svc.Register(r.Context(), &req)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "registration", Message: "Failed to register user", Code: "REGISTRATION_FAILED"},
		})
		requestCtx := api.GetRequestContext(r)
		h.log.Error("User registration failed",
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	response := RegisterResponse{
		Email:    user.Email,
		Username: user.Username,
	}
	api.WriteSuccess(w, http.StatusOK, response, "User registered successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("New user registered",
		"user_id", user.ID,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// VerifyEmailHandler handles HTTP requests to verify user email addresses.
//
// Supports both JSON body and token in URL path: /auth/email-verification/{token}
// Validates the verification token and marks the email as verified.
// Returns email verification confirmation.
func (h *HTTPHandler) VerifyEmailHandler(w http.ResponseWriter, r *http.Request) {
	// Support token in URL path: /auth/email-verification/{token}
	token := chi.URLParam(r, "token")
	var req VerifyEmailRequest
	if token != "" {
		req.Token = token
	} else {
		if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
			return
		}
	}

	// Verify email using the provided token
	serviceResp, err := h.svc.VerifyEmail(r.Context(), &req)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "verification", Message: "Failed to verify email", Code: "VERIFICATION_FAILED"},
		})
		return
	}
	outResp := VerifyEmailResponse{
		Email:         serviceResp.Email,
		EmailVerified: serviceResp.EmailVerified,
	}
	api.WriteSuccess(w, http.StatusOK, outResp, "Email verified successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Email verified successfully",
		"email", serviceResp.Email,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// LoginHandler handles HTTP requests to authenticate users and create sessions.
//
// Accepts a JSON body with identifier (email or username) and password.
// Returns a JWT token and user info on success, or an error on failure.
func (h *HTTPHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}
	// Explicit validation for required fields
	if req.Identifier == "" {
		api.WriteValidationError(w, "identifier", "Identifier is required", "IDENTIFIER_REQUIRED")
		return
	}
	if req.Password == "" {
		api.WriteValidationError(w, "password", "Password is required", "PASSWORD_REQUIRED")
		return
	}

	// Authenticate user credentials
	user, err := h.svc.Authenticate(r.Context(), req.Identifier, req.Password)
	if err != nil {
		_, msg := errors.ToHTTPResponse(err)
		api.WriteAuthenticationError(w, msg, "AUTHENTICATION_FAILED")
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Login failed",
			"identifier", "[REDACTED]",
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	// Generate JWT token for authenticated session
	token, err := h.svc.GenerateSessionToken(r.Context(), user.ID.String(), 24*time.Hour)
	if err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "token", Message: "Failed to generate session token", Code: "TOKEN_GENERATION_FAILED"},
		})
		return
	}

	response := LoginResponse{
		Token: token,
		User: UserResponse{
			ID:       user.ID,
			Email:    user.Email,
			Username: user.Username,
		},
	}
	api.WriteSuccess(w, http.StatusOK, response, "Login successful")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("User logged in",
		"user_id", user.ID,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// LogoutHandler handles HTTP requests to terminate user sessions.
//
// Invalidates the current session token and logs the user out.
// Returns logout confirmation message.
func (h *HTTPHandler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	header := r.Header.Get("Authorization")
	if header == "" {
		api.WriteValidationError(w, "authorization", "Authorization header is required", "MISSING_TOKEN")
		return
	}

	token := strings.TrimSpace(header)
	if parts := strings.SplitN(header, " ", 2); len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		token = strings.TrimSpace(parts[1])
	}
	if token == "" {
		api.WriteValidationError(w, "authorization", "Authorization token is required", "MISSING_TOKEN")
		return
	}

	if err := h.svc.DeleteSessionToken(r.Context(), token); err != nil {
		api.WriteInternalServerError(w, "Failed to logout", "LOGOUT_FAILED")
		return
	}

	api.WriteSuccess[interface{}](w, http.StatusOK, nil, "Logout successful")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("User logged out",
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// ForgotPasswordHandler handles HTTP requests to initiate password reset.
//
// Sends a password reset email if the user exists.
// Returns success message regardless of user existence for security.
func (h *HTTPHandler) ForgotPasswordHandler(w http.ResponseWriter, r *http.Request) {
	var req ForgotPasswordRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}
	// Explicit validation for required fields
	if req.Email == "" {
		api.WriteValidationError(w, "email", "Email is required", "EMAIL_REQUIRED")
		return
	}

	// Send password reset email
	if err := h.svc.ForgotPassword(r.Context(), req.Email); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "email", Message: "Failed to send password reset email", Code: "EMAIL_SEND_FAILED"},
		})
		return
	}

	response := ForgotPasswordResponse{}
	api.WriteSuccess(w, http.StatusOK, response, "Password reset email sent")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Password reset email sent",
		"email", "[REDACTED]",
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// ResetPasswordHandler handles HTTP requests to reset user passwords.
//
// Supports both JSON body and token in URL path: /auth/password-reset/{token}
// Validates the reset token and updates the user's password.
// Returns password reset confirmation message.
func (h *HTTPHandler) ResetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	// Support token in URL path: /auth/password-reset/{token}
	token := chi.URLParam(r, "token")
	var req ResetPasswordRequest
	if token != "" {
		req.Token = token
		// For reset password, we still need new_password from the body
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			api.WriteValidationError(w, "new_password", "New password is required", "MISSING_PASSWORD")
			return
		}
		// Overwrite token in case body also has it
		req.Token = token
	} else {
		if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
			return
		}
	}
	// Explicit validation for required fields
	if req.Token == "" {
		api.WriteValidationError(w, "token", "Token is required", "TOKEN_REQUIRED")
		return
	}
	if req.NewPassword == "" {
		api.WriteValidationError(w, "new_password", "New password is required", "PASSWORD_REQUIRED")
		return
	}

	// Reset password using the provided token
	if err := h.svc.ResetPassword(r.Context(), &req); err != nil {
		status, msg := errors.ToHTTPResponse(err)
		api.WriteError[interface{}](w, status, msg, []api.APIError{
			{Field: "reset", Message: "Failed to reset password", Code: "password-reset_FAILED"},
		})
		return
	}

	response := ResetPasswordResponse{}
	api.WriteSuccess(w, http.StatusOK, response, "Password has been reset successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Password reset successfully",
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// SendContactEmailHandler handles requests to send a contact email to social@keplorstudios.com.
func (h *HTTPHandler) SendContactEmailHandler(w http.ResponseWriter, r *http.Request) {
	var req SendContactEmailRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}
	// Validate required fields
	if req.Name == "" {
		api.WriteValidationError(w, "name", "Name is required", "NAME_REQUIRED")
		return
	}
	if req.Email == "" {
		api.WriteValidationError(w, "email", "Email is required", "EMAIL_REQUIRED")
		return
	}
	if req.Subject == "" {
		api.WriteValidationError(w, "subject", "Subject is required", "SUBJECT_REQUIRED")
		return
	}
	if req.Body == "" {
		api.WriteValidationError(w, "body", "Message body is required", "BODY_REQUIRED")
		return
	}

	// Compose a more informative email body
	emailBody := "--- Website Contact Form Submission ---\n" +
		"From: " + req.Name + " <" + req.Email + ">\n" +
		"Subject: " + req.Subject + "\n" +
		"Received at: " + time.Now().Format(time.RFC1123) + "\n" +
		"IP Address: " + r.RemoteAddr + "\n" +
		"----------------------------------------\n\n" +
		"Message:\n" + req.Body + "\n\n" +
		"--- End of Message ---\n"

	// Call service to send the email
	if err := h.svc.SendContactEmail(r.Context(), req.Email, "social@keplorstudios.com", req.Subject, emailBody); err != nil {
		api.WriteInternalServerError(w, "Failed to send email", "EMAIL_SEND_FAILED")
		return
	}

	// Send auto-reply to user
	autoReplySubject := "We received your message"
	autoReplyBody := "Hi " + req.Name + ",\n\nThank you for contacting Keplor Studios! Our team will get back to you soon.\n\nYour message:\n" + req.Body
	_ = h.svc.SendContactEmail(r.Context(), "social@keplorstudios.com", req.Email, autoReplySubject, autoReplyBody)

	api.WriteSuccess[interface{}](w, http.StatusOK, nil, "Email sent successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Contact email sent",
		"from_email", req.Email,
		"subject", req.Subject,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// RegisterRoutes mounts the auth domain routes onto the given router.
func (h *HTTPHandler) RegisterRoutes(r chi.Router, requestMiddleware *api.RequestMiddleware, authMiddleware func(http.Handler) http.Handler) {
	// Public auth endpoints (no authentication required)
	r.Group(func(r chi.Router) {
		r.Use(requestMiddleware.ValidateContentType)
		r.Post("/auth/register", http.HandlerFunc(h.RegisterHandler))
		r.Post("/auth/login", http.HandlerFunc(h.LoginHandler))
		r.Post("/auth/forgot-password", http.HandlerFunc(h.ForgotPasswordHandler))
		r.Post("/auth/password-reset", http.HandlerFunc(h.ResetPasswordHandler))
		r.Post("/auth/contact", http.HandlerFunc(h.SendContactEmailHandler))
	})

	// Protected auth endpoints (require valid session token)
	r.Group(func(r chi.Router) {
		r.Use(requestMiddleware.ValidateContentType)
		r.Use(authMiddleware)
		r.Put("/auth/update-user", http.HandlerFunc(h.UpdateUserHandler))
		r.Delete("/auth/delete-account", http.HandlerFunc(h.DeleteAccountHandler))
	})

	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Post("/auth/logout", http.HandlerFunc(h.LogoutHandler))
	})

	// Token/link based endpoints
	r.Post("/auth/password-reset/{token}", http.HandlerFunc(h.ResetPasswordHandler))
	r.Post("/auth/email-verification/{token}", http.HandlerFunc(h.VerifyEmailHandler))
}
