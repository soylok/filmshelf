package postgres

import (
	"context"
	"fmt"
)

func (repo *AuthRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	ctx, cancel := context.WithTimeout(ctx, repo.opTimeout)
	defer cancel()

	const query = `delete from filmshelf.sessions where token_hash = $1`
	if _, err := repo.querier.Exec(ctx, query, tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
