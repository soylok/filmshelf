package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/soylok/filmshelf/internal/core/domain"
	outbound "github.com/soylok/filmshelf/internal/features/auth/ports/out"
)

func (repo *AuthRepository) GetUserBySession(ctx context.Context, tokenHash string) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, repo.opTimeout)
	defer cancel()

	query := `select
		u.id,
		u.first_name,
		u.second_name,
		u.email,
		u.email_verified,
		u.role,
		u.version
	from filmshelf.users u
	join filmshelf.sessions s on s.user_id = u.id
	where s.token_hash = $1
		and s.expires_at > now()`
	var userModel UserModel
	row := repo.querier.QueryRow(ctx, query, tokenHash)
	err := row.Scan(
		&userModel.ID,
		&userModel.FirstName,
		&userModel.SecondName,
		&userModel.Email,
		&userModel.EmailVerified,
		&userModel.Role,
		&userModel.Version,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, outbound.ErrNotFound
		}
		return domain.User{}, fmt.Errorf("scan user by session: %w", err)
	}
	return userModel.ToDomain(), nil
}
