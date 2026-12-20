package onboarding

import (
	"context"
	"fmt"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func (r *OnboardingStorage) CompleteUserOnboarding(ctx context.Context, onboarding models.UserOnboarding) error {
	const completeUserOnboardingQuery = `
		UPDATE session_beta.user_onboardings
		SET
			completed_at = $3,
			updated_at = $4
		WHERE user_id = $1
			AND onboarding_id = $2
			AND completed_at IS NULL;
	`

	_, err := r.DB.Exec(ctx, completeUserOnboardingQuery, onboarding.UserID, onboarding.OnboardingID, onboarding.CompletedAt, onboarding.UpdatedAt)
	if err != nil {
		return fmt.Errorf("DB.Exec(): %w", err)
	}

	return nil
}
