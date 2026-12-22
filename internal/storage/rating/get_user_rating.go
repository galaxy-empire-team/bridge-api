package rating

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func (r *RatingStorage) GetUserRating(ctx context.Context, userID uuid.UUID) (uint64, error) {
	const getUserRatingQuery = `
		SELECT spent_resources
		FROM session_beta.r_users
		WHERE user_id = $1
			AND version = (
				SELECT MAX(version)
				FROM session_beta.r_versions
				WHERE status = 'success' AND type = 'economy_points'
			);
	`

	var rating uint64

	err := r.DB.QueryRow(ctx, getUserRatingQuery, userID).Scan(&rating)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, models.ErrUserRatingNotFound
		}

		return 0, fmt.Errorf("DB.QueryRow.Scan(): %w", err)
	}

	return rating, nil
}
