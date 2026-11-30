package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/soylok/filmshelf/internal/core/apperrors"
	"github.com/soylok/filmshelf/internal/core/domain"
	outbound "github.com/soylok/filmshelf/internal/features/auth/ports/out"
)

func (s *AuthService) AuthenticateSession(ctx context.Context, token string) (domain.User, error) {
	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])

	user, err := s.repo.GetUserBySession(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, outbound.ErrNotFound) {
			return domain.User{}, &apperrors.Error{
				Type:    apperrors.ErrUnauthorized,
				Message: "invalid session",
				Cause:   err,
			}
		}
		return domain.User{}, fmt.Errorf("get user by session: %w", err)
	}
	return user, nil
}
