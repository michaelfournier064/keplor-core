package email

import (
	"net/http"
	"time"

	"github.com/KeplorStudios/keplor-core/common/api"
	"github.com/KeplorStudios/keplor-core/common/logger"
)

// HTTPHandler handles HTTP requests for email operations.
type HTTPHandler struct {
	svc *EmailService
	log logger.Logger
}

// NewHTTPHandler creates a new email HTTP handler with the given email service and logger.
func NewHTTPHandler(svc *EmailService, log logger.Logger) *HTTPHandler {
	return &HTTPHandler{svc: svc, log: log}
}

// SendEmail handles HTTP requests to send emails via the email service.
func (h *HTTPHandler) SendEmail(w http.ResponseWriter, r *http.Request) {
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
