package http

import (
	"fmt"
	"net/http"

	"github.com/soylok/filmshelf/internal/core/apperrors"
	"github.com/soylok/filmshelf/internal/core/logger"
	"github.com/soylok/filmshelf/internal/core/transport/response"
)

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := logger.FromContext(ctx)
	responder := response.NewResponder(logger, w)

	cookie, err := r.Cookie("session")
	if err != nil {
		responder.ErrorResponse(&apperrors.Error{
			Type:    apperrors.ErrUnauthorized,
			Message: "authentication required",
			Cause:   err,
		})
		return
	}

	user, err := h.service.AuthenticateSession(ctx, cookie.Value)
	if err != nil {
		responder.ErrorResponse(fmt.Errorf("get current user: %w", err))
		return
	}
	responder.JSONResponse(UserToDTO(user), http.StatusOK)
}
