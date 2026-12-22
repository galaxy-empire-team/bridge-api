package onboarding

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/pkg/consts"
)

// getOnboardingTasks gets the current onboarding tasks for the user with completion statuses.
func (s *Service) getOnboardingTasks(ctx context.Context, userID uuid.UUID, planetID uuid.UUID) (models.UserOnboarding, error) {
	userOnboarding, err := s.onboardingStorage.GetCurrentUserOnboarding(ctx, userID)
	if err != nil {
		if !errors.Is(err, models.ErrOnboardingNotFound) {
			return models.UserOnboarding{}, fmt.Errorf("onboardingStorage.GetCurrentUserOnboarding(): %w", err)
		}

		userOnboarding, err = s.startOnboarding(ctx, userID)
		if err != nil {
			return models.UserOnboarding{}, fmt.Errorf("startOnboarding(): %w", err)
		}
	}

	err = s.setCompletionStatus(ctx, userID, planetID, userOnboarding.Progress)
	if err != nil {
		return models.UserOnboarding{}, fmt.Errorf("setCompletionStatus(): %w", err)
	}

	return userOnboarding, nil
}

func (s *Service) startOnboarding(ctx context.Context, userID uuid.UUID) (models.UserOnboarding, error) {
	initialID, err := s.registry.GetInitialOnboardingID()
	if err != nil {
		return models.UserOnboarding{}, fmt.Errorf("registry.GetInitialOnboardingID(): %w", err)
	}

	stage, err := s.registry.GetOnboardingStageByID(initialID)
	if err != nil {
		return models.UserOnboarding{}, fmt.Errorf("registry.GetOnboardingStageByID(): %w", err)
	}

	userOnboarding := models.UserOnboarding{
		UserID:       userID,
		OnboardingID: initialID,
		Progress:     s.mapRegistryTasksToUserTasks(stage),
		StartedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err = s.onboardingStorage.CreateUserOnboarding(ctx, userOnboarding)
	if err != nil {
		return models.UserOnboarding{}, fmt.Errorf("onboardingStorage.CreateUserOnboarding(): %w", err)
	}

	return userOnboarding, nil
}

// setCompletionStatus checks the current user's tasks and update their completion status in input slice.
func (s *Service) setCompletionStatus(ctx context.Context, userID uuid.UUID, planetID uuid.UUID, progress []models.OnboardingTaskProgress) error {
	for idx := range progress {
		switch progress[idx].Type {
		case consts.OnboardingTaskTypeBuild:
			buildingStats, err := s.registry.GetBuildingStatsByID(consts.BuildingID(progress[idx].ID))
			if err != nil {
				return fmt.Errorf("registry.GetBuildingStatsByID(): %w", err)
			}

			currentBuildingStats, err := s.repository.GetBuildingByType(ctx, planetID, buildingStats.Type)
			if err != nil {
				return fmt.Errorf("repository.GetBuildingByType(): %w", err)
			}

			if currentBuildingStats.Level >= buildingStats.Level {
				progress[idx].IsCompleted = true
			}
		case consts.OnboardingTaskTypeTech:
			researchStats, err := s.registry.GetResearchStatsByID(consts.ResearchID(progress[idx].ID))
			if err != nil {
				return fmt.Errorf("registry.GetResearchStatsByID(): %w", err)
			}

			currentResearchStats, err := s.repository.GetResearchByType(ctx, userID, researchStats.Type)
			if err != nil {
				return fmt.Errorf("repository.GetResearchByType(): %w", err)
			}

			if currentResearchStats.Level >= researchStats.Level {
				progress[idx].IsCompleted = true
			}
		case consts.OnboardingTaskTypeRating:
			currentRating, err := s.ratingStorage.GetUserRating(ctx, userID)
			if err != nil {
				if !errors.Is(err, models.ErrUserRatingNotFound) {
					return fmt.Errorf("ratingStorage.GetUserRating(): %w", err)
				}

				currentRating = 0
			}

			calculatedRating := s.repository.CalculateRatingResourcesScore(currentRating)
			progress[idx].CurrentCount = calculatedRating
			if calculatedRating >= progress[idx].Count {
				progress[idx].IsCompleted = true
			}
		}
	}

	return nil
}
