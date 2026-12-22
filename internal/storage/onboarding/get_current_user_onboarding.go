package onboarding

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func (r *OnboardingStorage) GetCurrentUserOnboarding(ctx context.Context, userID uuid.UUID) (models.UserOnboarding, error) {
	const getCurrentUserOnboardingQuery = `
		SELECT
			user_id,
			onboarding_id,
			progress,
			started_at,
			completed_at,
			updated_at
		FROM session_beta.user_onboardings
		WHERE user_id = $1 AND onboarding_id = (
			SELECT MAX(onboarding_id) 
			FROM session_beta.user_onboardings 
			WHERE user_id = $1
		)
	`

	var (
		userOnboarding models.UserOnboarding
		completedAt    *time.Time
		storedProgress progress
	)

	err := r.DB.QueryRow(ctx, getCurrentUserOnboardingQuery, userID).Scan(
		&userOnboarding.UserID,
		&userOnboarding.OnboardingID,
		&storedProgress,
		&userOnboarding.StartedAt,
		&completedAt,
		&userOnboarding.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.UserOnboarding{}, models.ErrOnboardingNotFound
		}

		return models.UserOnboarding{}, fmt.Errorf("DB.QueryRow.Scan(): %w", err)
	}

	userOnboarding.Progress = fromProgress(storedProgress)
	if completedAt != nil {
		userOnboarding.CompletedAt = *completedAt
	}

	return userOnboarding, nil
}
