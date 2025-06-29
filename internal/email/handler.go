// Package email provides HTTP handlers for email operations in the Keplor Core API.
// It includes email sending, template management, and email validation endpoints
// with support for both plain text and HTML email formats.
//
// The package is organized into the following components:
//   - Handlers: HTTP request handlers for email endpoints
//   - Service: Business logic implementation for email sending
//   - Repository: Data access layer for email persistence
//   - DTOs: Request and response data structures for email operations
//
// Example usage:
//
//	emailHandler := email.NewHTTPHandler(emailService, logger)
//	router.Post("/email/send", http.HandlerFunc(emailHandler.SendEmail))
//
// Dependencies:
//   - common/api: Request and response handling utilities
//   - common/logger: Application logging interface
package email

import (
	"net/http"
	"time"

	"github.com/KeplorStudios/keplor-core/common/api"
	"github.com/KeplorStudios/keplor-core/common/logger"
)

// HTTPHandler handles HTTP requests for email operations.
// It provides endpoints for email sending and management.
type HTTPHandler struct {
	svc *EmailService // Email service for business logic
	log logger.Logger // Application logger for request logging
}

// NewHTTPHandler creates a new email HTTP handler with the given email service and logger.
//
// Parameters:
//   - svc: Email service for business logic
//   - log: Application logger for request logging
//
// Returns:
//   - *HTTPHandler: Initialized email HTTP handler
func NewHTTPHandler(svc *EmailService, log logger.Logger) *HTTPHandler {
	return &HTTPHandler{svc: svc, log: log}
}

// SendEmailHandler handles HTTP requests to send emails via the email service.
//
// Sends a plain text email to the specified recipient.
// Returns email sending confirmation with metadata.
func (h *HTTPHandler) SendEmailHandler(w http.ResponseWriter, r *http.Request) {
	var req SendEmailRequest
	if err := api.HandleRequestParseWithLogging(w, r, &req, h.log); err != nil {
		return
	}

	if err := h.svc.SendPlainEmail(r.Context(), req.To, req.Subject, req.Body); err != nil {
		api.WriteInternalServerError(w, "Email sending failed", "EMAIL_SEND_FAILED")
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Email sending failed",
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
		return
	}

	response := SendEmailResponse{
		Message: "Email sent successfully",
		EmailID: "", // Set actual email ID if available from service
		SentAt:  time.Now(),
	}

	api.WriteSuccess[SendEmailResponse](w, http.StatusOK, response, "Email sent successfully")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Email sent successfully",
		"to", req.To,
		"subject", req.Subject,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}
