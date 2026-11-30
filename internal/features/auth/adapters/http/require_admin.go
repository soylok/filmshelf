package http

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/soylok/filmshelf/internal/core/apperrors"
	"github.com/soylok/filmshelf/internal/core/domain"
	"github.com/soylok/filmshelf/internal/core/logger"
	"github.com/soylok/filmshelf/internal/core/transport/middleware"
	"github.com/soylok/filmshelf/internal/core/transport/response"
	inbound "github.com/soylok/filmshelf/internal/features/auth/ports/in"
)

func RequireAdmin(s inbound.AuthService) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := logger.FromContext(ctx)
			responder := response.NewResponder(logger, w)

			tokenCookie, err := r.Cookie("session")
			if errors.Is(err, http.ErrNoCookie) {
				responder.ErrorResponse(&apperrors.Error{
					Type:    apperrors.ErrUnauthorized,
					Message: "authentication required",
					Cause:   err,
				})
				return
			}

			user, err := s.AuthenticateSession(ctx, tokenCookie.Value)
			if err != nil {
				responder.ErrorResponse(fmt.Errorf("require admin: %w", err))
				return
			}
			if user.Role != domain.RoleAdmin {
				responder.ErrorResponse(&apperrors.Error{
					Type:    apperrors.ErrForbidden,
					Message: "admin role required",
				})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
