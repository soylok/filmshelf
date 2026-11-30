package http

import (
	"fmt"
	"net/http"

	"github.com/soylok/filmshelf/internal/core/logger"
	"github.com/soylok/filmshelf/internal/core/transport/response"
)

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := logger.FromContext(ctx)
	responder := response.NewResponder(logger, w)

	cookie, err := r.Cookie("session")
	if err == nil {
		if err := h.service.Logout(ctx, cookie.Value); err != nil {
			responder.ErrorResponse(fmt.Errorf("logout: %w", err))
			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	responder.NoContentResponse()
}
