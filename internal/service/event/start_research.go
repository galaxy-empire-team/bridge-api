package event

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/pkg/consts"
)

func (s *Service) StartResearch(ctx context.Context, userID uuid.UUID, planet uuid.UUID, currentResearchID consts.ResearchID) (models.ResearchProgressInfo, error) {
	if err := s.repository.CheckPlanetOwner(ctx, userID, planet); err != nil {
		return models.ResearchProgressInfo{}, fmt.Errorf("CheckPlanetOwner(): %w", err)
	}

	researchInProgress, err := s.eventStorage.CheckResearchInProgress(ctx, userID)
	if err != nil {
		return models.ResearchProgressInfo{}, fmt.Errorf("researchStorage.CheckResearchInProgress(): %w", err)
	}

	if researchInProgress {
		return models.ResearchProgressInfo{}, models.ErrResearchInProgress
	}

	userResearches, err := s.researchStorage.GetAllUserResearches(ctx, userID)
	if err != nil {
		return models.ResearchProgressInfo{}, fmt.Errorf("researchStorage.GetAllUserResearches(): %w", err)
	}

	if !slices.Contains(userResearches, currentResearchID) {
		researchStats, err := s.registry.GetResearchStatsByID(currentResearchID)
		if err != nil {
			return models.ResearchProgressInfo{}, fmt.Errorf("registry.GetResearchStatsByID(): %w", err)
		}

		if researchStats.Level != consts.ZeroResearchLevel {
			return models.ResearchProgressInfo{}, models.ErrUserHasNotResearch
		}

		// Check if user already has research
		for _, userResearchID := range userResearches {
			userResearchStats, err := s.registry.GetResearchStatsByID(userResearchID)
			if err != nil {
				return models.ResearchProgressInfo{}, fmt.Errorf("registry.GetResearchStatsByID(): %w", err)
			}

			if userResearchStats.Type == researchStats.Type {
				return models.ResearchProgressInfo{}, models.ErrUserAlreadyHasResearch
			}
		}
	}

	err = s.repository.RecalcResources(ctx, userID, planet)
	if err != nil {
		return models.ResearchProgressInfo{}, fmt.Errorf("recalcResources(): %w", err)
	}

	researchProgress := models.ResearchProgressInfo{
		ResearchID: currentResearchID,
	}

	speedMultiplier, err := s.getLaboratorySpeedMultiplier(ctx, planet)
	if err != nil {
		return models.ResearchProgressInfo{}, fmt.Errorf("getLaboratorySpeedMultiplier(): %w", err)
	}

	return researchProgress, s.txManager.ExecEventTx(ctx, func(ctx context.Context, planetRepo TxStorages) error {
		researchEvent, err := s.generateEventForResearch(ctx, userID, planet, currentResearchID, speedMultiplier, planetRepo)
		if err != nil {
			return fmt.Errorf("generateEventForResearch(): %w", err)
		}

		err = planetRepo.CreateResearchEvent(ctx, researchEvent)
		if err != nil {
			return fmt.Errorf("planetStorage.CreateResearchEvent(): %w", err)
		}

		researchProgress.StartedAt = researchEvent.StartedAt
		researchProgress.FinishedAt = researchEvent.FinishedAt

		return nil
	})
}

func (s *Service) generateEventForResearch(ctx context.Context, user_id uuid.UUID, planetID uuid.UUID, currentResearchID consts.ResearchID, speedMultiplier float64, planetRepo TxStorages) (models.ResearchEvent, error) {
	nextLvlResearchID, err := s.registry.GetResearchNextLvlID(currentResearchID)
	if err != nil {
		return models.ResearchEvent{}, fmt.Errorf("registry.GetResearchNextLvlID(): %w", err)
	}

	nextLvlResearchStats, err := s.registry.GetResearchStatsByID(nextLvlResearchID)
	if err != nil {
		return models.ResearchEvent{}, fmt.Errorf("registry.GetResearchStatsByID(): %w", err)
	}

	// Calculate resources
	resources, err := planetRepo.GetResourcesForUpdate(ctx, planetID)
	if err != nil {
		return models.ResearchEvent{}, fmt.Errorf("planetRepo.GetResourcesForUpdate(): %w", err)
	}

	if resources.Metal < nextLvlResearchStats.MetalCost ||
		resources.Crystal < nextLvlResearchStats.CrystalCost ||
		resources.Gas < nextLvlResearchStats.GasCost {
		return models.ResearchEvent{}, models.ErrNotEnoughResources
	}

	leftResources := models.Resources{
		Metal:     resources.Metal - nextLvlResearchStats.MetalCost,
		Crystal:   resources.Crystal - nextLvlResearchStats.CrystalCost,
		Gas:       resources.Gas - nextLvlResearchStats.GasCost,
		UpdatedAt: resources.UpdatedAt,
	}

	err = planetRepo.SetResources(ctx, planetID, leftResources)
	if err != nil {
		return models.ResearchEvent{}, fmt.Errorf("planetRepo.SetResources(): %w", err)
	}

	startedAt := time.Now().UTC()
	secondsToUpgrade := float64(nextLvlResearchStats.ResearchTimeS) / speedMultiplier
	finishedAt := startedAt.Add(time.Duration(secondsToUpgrade) * time.Second).UTC()
	researchEvent := models.ResearchEvent{
		UserID:     user_id,
		ResearchID: currentResearchID,
		StartedAt:  startedAt,
		FinishedAt: finishedAt,
	}

	return researchEvent, nil
}

func (s *Service) getLaboratorySpeedMultiplier(ctx context.Context, planetID uuid.UUID) (float64, error) {
	laboratoryStats, err := s.repository.GetBuildingByType(ctx, planetID, consts.BuildingTypeResearchLab)
	if err != nil {
		return 0, fmt.Errorf("repository.GetBuildingByType(): %w", err)
	}

	return float64(laboratoryStats.Bonuses.ResearchSpeed), nil
}
