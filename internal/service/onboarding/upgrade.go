package onboarding

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/pkg/consts"
)

func (s *Service) Upgrade(ctx context.Context, userID uuid.UUID, planetID uuid.UUID) (models.UserOnboarding, error) {
	if err := s.repository.CheckPlanetOwner(ctx, userID, planetID); err != nil {
		return models.UserOnboarding{}, fmt.Errorf("repository.CheckPlanetOwner(): %w", err)
	}

	userOnboarding, err := s.getOnboardingTasks(ctx, userID, planetID)
	if err != nil {
		return models.UserOnboarding{}, fmt.Errorf("getOnboardingTasks(): %w", err)
	}

	for _, task := range userOnboarding.Progress {
		if !task.IsCompleted {
			return models.UserOnboarding{}, models.ErrOnboardingTasksNotCompleted
		}
	}

	currentOnboardingStage, err := s.registry.GetOnboardingStageByID(userOnboarding.OnboardingID)
	if err != nil {
		return models.UserOnboarding{}, fmt.Errorf("registry.GetOnboardingStageByID(): %w", err)
	}

	completedAt := time.Now()
	nextOnboarding, hasNext := s.buildNextOnboarding(userID, userOnboarding.OnboardingID)

	err = s.txManager.ExecOnboardingTx(ctx, func(ctx context.Context, storages TxStorages) error {
		err := storages.AddResources(ctx, planetID, models.Resources{
			Metal:   currentOnboardingStage.Rewards.Resources.Metal,
			Crystal: currentOnboardingStage.Rewards.Resources.Crystal,
			Gas:     currentOnboardingStage.Rewards.Resources.Gas,
		})
		if err != nil {
			return fmt.Errorf("AddResources(): %w", err)
		}

		for _, fleetUnit := range currentOnboardingStage.Rewards.Fleet {
			err = storages.AddFleet(ctx, planetID, models.FleetUnitCount{
				ID:    fleetUnit.ID,
				Count: fleetUnit.Count,
			})
			if err != nil {
				return fmt.Errorf("AddFleet(): %w", err)
			}
		}

		userOnboarding.CompletedAt = completedAt
		userOnboarding.UpdatedAt = completedAt

		err = storages.CompleteUserOnboarding(ctx, userOnboarding)
		if err != nil {
			return fmt.Errorf("CompleteUserOnboarding(): %w", err)
		}

		if hasNext {
			err = storages.CreateUserOnboarding(ctx, nextOnboarding)
			if err != nil {
				return fmt.Errorf("CreateUserOnboarding(): %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return models.UserOnboarding{}, fmt.Errorf("txManager.ExecOnboardingTx(): %w", err)
	}

	if !hasNext {
		return models.UserOnboarding{}, models.ErrOnboardingStageMaxLevelReached
	}

	err = s.setCompletionStatus(ctx, userID, planetID, nextOnboarding.Progress)
	if err != nil {
		return models.UserOnboarding{}, fmt.Errorf("setCompletionStatus(): %w", err)
	}

	return nextOnboarding, nil
}

func (s *Service) buildNextOnboarding(userID uuid.UUID, currentID consts.OnboardingID) (models.UserOnboarding, bool) {
	nextID := currentID + 1

	stage, err := s.registry.GetOnboardingStageByID(nextID)
	if err != nil {
		return models.UserOnboarding{}, false
	}

	tasks := s.mapRegistryTasksToUserTasks(stage)

	now := time.Now()

	return models.UserOnboarding{
		UserID:       userID,
		OnboardingID: nextID,
		Progress:     tasks,
		StartedAt:    now,
		UpdatedAt:    now,
	}, true
}
