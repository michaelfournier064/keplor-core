package port

import (
	common "github.com/KeplorStudios/keplor-core/internal/common"
)

// RegisterRequest is the registration payload.
type RegisterRequest struct {
	// Email is the user's email address.
	Email string `json:"email" validate:"required,email"`
	// Username is the user's desired username.
	Username string `json:"username" validate:"required,min=3,max=20,excludesall="`
	// Password is the user's password.
	Password string `json:"password" validate:"required,min=8,max=64,excludesall= "`
}

// Validate checks RegisterRequest fields.
func (r *RegisterRequest) Validate() error {
	if r.Email == "" {
		return &common.ValidationError{Field: "Email", Message: common.ErrMsgEmailRequired}
	}
	if !common.IsValidEmail(r.Email) {
		return &common.ValidationError{Field: "Email", Message: common.ErrMsgInvalidEmail}
	}
	if r.Password == "" {
		return &common.ValidationError{Field: "Password", Message: common.ErrMsgPasswordRequired}
	}
	if !common.IsValidPassword(r.Password) {
		return &common.ValidationError{Field: "Password", Message: common.ErrMsgInvalidPassword}
	}
	if r.Username == "" {
		return &common.ValidationError{Field: "Username", Message: common.ErrMsgUsernameRequired}
	}
	if len(r.Username) < 3 || len(r.Username) > 20 || !common.IsValidUsername(r.Username) {
		return &common.ValidationError{Field: "Username", Message: common.ErrMsgInvalidUsername}
	}
	return nil
}

// VerifyEmailRequest is the email verification payload.
type VerifyEmailRequest struct {
	Token    string `json:"token"`
	Email    string `json:"email,omitempty" validate:"email"`
	Password string `json:"password,omitempty"`
}

// Validate checks VerifyEmailRequest fields.
func (r *VerifyEmailRequest) Validate() error {
	if r.Token == "" {
		return common.NewHTTPError(400, common.ErrMsgTokenRequired, nil)
	}
	return nil
}

// VerifyEmailResponse after email verification.
type VerifyEmailResponse struct {
	Email         string `json:"email"`          // The email address that was verified
	EmailVerified bool   `json:"email_verified"` // Indicates if the email was successfully verified
	Message       string `json:"message"`        // Confirmation message
}

// RegisterResponse after registration.
type RegisterResponse struct {
	// Email is the user's email address.
	Email string `json:"email"`
	// Username is the user's username.
	Username string `json:"username"`
}

// LoginRequest is the login payload.
type LoginRequest struct {
	// Identifier is the user's email or username.
	Identifier string `json:"identifier" validate:"required"`
	// Password is the user's password.
	Password string `json:"password" validate:"required,min=8,max=64,excludesall= "`
}

// Validate checks LoginRequest fields.
func (r *LoginRequest) Validate() error {
	if r.Identifier == "" {
		return &common.ValidationError{Field: "Identifier", Message: "Email or username is required"}
	}
	if r.Password == "" {
		return &common.ValidationError{Field: "Password", Message: common.ErrMsgPasswordRequired}
	}
	if len(r.Password) < 8 {
		return &common.ValidationError{Field: "Password", Message: common.ErrMsgInvalidPassword}
	}
	if len(r.Password) > 64 {
		return &common.ValidationError{Field: "Password", Message: common.ErrMsgInvalidPassword}
	}
	if common.ContainsWhitespace(r.Password) {
		return &common.ValidationError{Field: "Password", Message: common.ErrMsgInvalidPassword}
	}
	return nil
}

// LoginResponse after login.
type LoginResponse struct {
	// Token is the JWT or session token for the logged-in user.
	Token string `json:"token"`
}

// ForgotPasswordRequest is the password reset request payload.
type ForgotPasswordRequest struct {
	// Email is the user's email address.
	Email string `json:"email"`
}

// Validate checks ForgotPasswordRequest fields.
func (r *ForgotPasswordRequest) Validate() error {
	if r.Email == "" {
		return common.NewHTTPError(400, common.ErrMsgEmailRequired, nil)
	}
	if !common.IsValidEmail(r.Email) {
		return common.NewHTTPError(400, common.ErrMsgInvalidEmail, nil)
	}
	return nil
}

// ForgotPasswordResponse after password reset request.
type ForgotPasswordResponse struct {
	// Message is a confirmation message for the password reset request.
	Message string `json:"message"`
}

// ResetPasswordRequest is the password reset payload.
type ResetPasswordRequest struct {
	// Token is the password reset token.
	Token string `json:"token"`
	// NewPassword is the new password for the user.
	NewPassword string `json:"new_password"`
}

// Validate checks ResetPasswordRequest fields.
func (r *ResetPasswordRequest) Validate() error {
	if r.Token == "" {
		return common.NewHTTPError(400, common.ErrMsgTokenRequired, nil)
	}
	if r.NewPassword == "" {
		return common.NewHTTPError(400, common.ErrMsgNewPasswordRequired, nil)
	}
	if !common.IsValidPassword(r.NewPassword) {
		return common.NewHTTPError(400, common.ErrMsgInvalidPassword, nil)
	}
	return nil
}

// ResetPasswordResponse after successful password reset.
type ResetPasswordResponse struct {
	// Message is a confirmation message for the successful password reset.
	Message string `json:"message"`
}

// DeleteAccountRequest is the account deletion payload.
type DeleteAccountRequest struct {
	Identifier   string `json:"identifier"`
	Password     string `json:"password"`
	Confirmation string `json:"confirmation"`
}

// DeleteAccountResponse after account deletion.
type DeleteAccountResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// LogoutResponse after successful logout.
type LogoutResponse struct {
	Message string `json:"message"`
}

func (r *UpdateUserRequest) Validate() error {
	if !common.IsValidEmail(r.Email) {
		return common.NewHTTPError(400, common.ErrMsgInvalidEmail, nil)
	}
	if !common.IsValidPassword(r.Password) {
		return common.NewHTTPError(400, common.ErrMsgInvalidPassword, nil)
	}
	if r.Username != "" && !common.IsValidUsername(r.Username) {
		return common.NewHTTPError(400, common.ErrMsgInvalidUsername, nil)
	}
	return nil
}

// UpdateUserRequest is the user update payload.
type UpdateUserRequest struct {
	Email    string `json:"email,omitempty" validate:"omitempty,email"`
	Username string `json:"username,omitempty" validate:"omitempty,min=3,max=20,excludesall="`
	Password string `json:"password,omitempty" validate:"omitempty,min=8,max=64,excludesall= "`
}

// UpdateUserResponse after user update.
type UpdateUserResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
