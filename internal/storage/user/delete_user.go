package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func (r *UserStorage) DeleteUser(ctx context.Context, userID uuid.UUID, deletedLogin string) error {
	const deleteUserQuery = `
		UPDATE session_beta.users
		SET
			deleted_login = login,
			login = $2,
			deleted_at = NOW()
		WHERE id = $1
			AND deleted_at IS NULL;
	`

	cmd, err := r.DB.Exec(ctx, deleteUserQuery, userID, deletedLogin)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
			return models.ErrUserAlreadyExists
		}

		return fmt.Errorf("DB.Exec(): %w", err)
	}

	if cmd.RowsAffected() == 0 {
		return models.ErrUserNotFound
	}

	return nil
}
