package onboarding

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func (r *OnboardingStorage) CreateUserOnboarding(ctx context.Context, userOnboarding models.UserOnboarding) error {
	const createUserOnboardingQuery = `
		INSERT INTO session_beta.user_onboardings (
			user_id,
			onboarding_id,
			progress,
			started_at,
			updated_at
		) VALUES (
			$1,
			$2,
			$3,
			$4,
			$5
		);
	`

	progressJSON, err := json.Marshal(toProgress(userOnboarding.Progress))
	if err != nil {
		return fmt.Errorf("json.Marshal(): %w", err)
	}

	_, err = r.DB.Exec(
		ctx,
		createUserOnboardingQuery,
		userOnboarding.UserID,
		userOnboarding.OnboardingID,
		progressJSON,
		userOnboarding.StartedAt,
		userOnboarding.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("DB.Exec(): %w", err)
	}

	return nil
}
