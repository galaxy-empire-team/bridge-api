package onboarding

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func (s *Service) GetCurrent(ctx context.Context, userID uuid.UUID, planetID uuid.UUID) (models.UserOnboarding, error) {
	if err := s.repository.CheckPlanetOwner(ctx, userID, planetID); err != nil {
		return models.UserOnboarding{}, fmt.Errorf("repository.CheckPlanetOwner(): %w", err)
	}

	userOnboarding, err := s.getOnboardingTasks(ctx, userID, planetID)
	if err != nil {
		return models.UserOnboarding{}, fmt.Errorf("getOnboardingTasks(): %w", err)
	}

	if !userOnboarding.CompletedAt.IsZero() {
		return models.UserOnboarding{}, models.ErrOnboardingStageMaxLevelReached
	}

	return userOnboarding, nil
}
