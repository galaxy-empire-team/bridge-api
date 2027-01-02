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

func (s *Service) StartBuildingUpgrade(ctx context.Context, userID uuid.UUID, planetID uuid.UUID, buildingID consts.BuildingID) (models.FinishTime, error) {
	if err := s.repository.CheckPlanetOwner(ctx, userID, planetID); err != nil {
		return models.FinishTime{}, fmt.Errorf("CheckPlanetOwner(): %w", err)
	}

	currentBuildsCount, err := s.eventStorage.GetBuildsInProgressCount(ctx, planetID)
	if err != nil {
		return models.FinishTime{}, fmt.Errorf("planetStorage.GetBuildsInProgressCount(): %w", err)
	}

	if currentBuildsCount >= consts.MaxBuildingsInProgress {
		return models.FinishTime{}, models.ErrTooManyBuildingsInProgress
	}

	planetBuildingIDs, err := s.planetStorage.GetAllPlanetBuildings(ctx, planetID)
	if err != nil {
		return models.FinishTime{}, fmt.Errorf("planetStorage.GetAllPlanetBuildings(): %w", err)
	}

	if !slices.Contains(planetBuildingIDs, buildingID) {
		buildStats, err := s.registry.GetBuildingStatsByID(buildingID)
		if err != nil {
			return models.FinishTime{}, fmt.Errorf("registry.GetBuildingStatsByID(): %w", err)
		}

		if buildStats.Level != consts.ZeroBuildingLevel {
			return models.FinishTime{}, models.ErrBuildingNotFound
		}

		// Check if user already has building
		for _, planetBuildingID := range planetBuildingIDs {
			planetBuildingStats, err := s.registry.GetBuildingStatsByID(planetBuildingID)
			if err != nil {
				return models.FinishTime{}, fmt.Errorf("registry.GetBuildingStatsByID(): %w", err)
			}

			if planetBuildingStats.Type == buildStats.Type {
				return models.FinishTime{}, models.ErrUserAlreadyHasBuilding
			}
		}
	}

	speedMultiplier, err := s.getFactorySpeedMultiplier(ctx, planetBuildingIDs)
	if err != nil {
		return models.FinishTime{}, fmt.Errorf("getFactorySpeedMultiplier(): %w", err)
	}

	err = s.repository.RecalcResources(ctx, userID, planetID)
	if err != nil {
		return models.FinishTime{}, fmt.Errorf("recalcResources(): %w", err)
	}

	finishTime := models.FinishTime{}

	return finishTime, s.txManager.ExecEventTx(ctx, func(ctx context.Context, planetRepo TxStorages) error {
		buildEvent, err := s.generateEventForExistingBuilding(ctx, planetID, buildingID, speedMultiplier, planetRepo)
		if err != nil {
			return fmt.Errorf("generateEventForExistingBuilding(): %w", err)
		}

		err = planetRepo.CreateBuildingEvent(ctx, buildEvent)
		if err != nil {
			return fmt.Errorf("planetStorage.CreateBuildingEvent(): %w", err)
		}

		finishTime.StartedAt = buildEvent.StartedAt
		finishTime.FinishedAt = buildEvent.FinishedAt

		return nil
	})
}

func (s *Service) generateEventForExistingBuilding(ctx context.Context, planetID uuid.UUID, buildingID consts.BuildingID, speedMultiplier float64, planetRepo TxStorages) (models.BuildEvent, error) {
	nextLvlBuildingID, err := s.registry.GetBuildingNextLvlID(buildingID)
	if err != nil {
		return models.BuildEvent{}, fmt.Errorf("registry.GetBuildingNextLvlID(): %w", err)
	}

	nextLvlStats, err := s.registry.GetBuildingStatsByID(nextLvlBuildingID)
	if err != nil {
		return models.BuildEvent{}, fmt.Errorf("registry.GetBuildingStatsByID(): %w", err)
	}

	resources, err := planetRepo.GetResourcesForUpdate(ctx, planetID)
	if err != nil {
		return models.BuildEvent{}, fmt.Errorf("planetRepo.GetResourcesForUpdate(): %w", err)
	}

	if resources.Metal < nextLvlStats.MetalCost ||
		resources.Crystal < nextLvlStats.CrystalCost ||
		resources.Gas < nextLvlStats.GasCost {
		return models.BuildEvent{}, models.ErrNotEnoughResources
	}

	leftResources := models.Resources{
		Metal:     resources.Metal - nextLvlStats.MetalCost,
		Crystal:   resources.Crystal - nextLvlStats.CrystalCost,
		Gas:       resources.Gas - nextLvlStats.GasCost,
		UpdatedAt: resources.UpdatedAt,
	}

	err = planetRepo.SetResources(ctx, planetID, leftResources)
	if err != nil {
		return models.BuildEvent{}, fmt.Errorf("planetRepo.SetResources(): %w", err)
	}

	startedAt := time.Now().UTC()
	secondsToUpgrade := float64(nextLvlStats.UpgradeTimeS) / speedMultiplier
	finishedAt := startedAt.Add(time.Duration(secondsToUpgrade) * time.Second).UTC()
	buildEvent := models.BuildEvent{
		PlanetID:   planetID,
		BuildingID: buildingID,
		StartedAt:  startedAt,
		FinishedAt: finishedAt,
	}

	return buildEvent, nil
}

func (s *Service) getFactorySpeedMultiplier(ctx context.Context, buildingIDs []consts.BuildingID) (float64, error) {
	for _, buildingID := range buildingIDs {
		buildingStats, err := s.registry.GetBuildingStatsByID(buildingID)
		if err != nil {
			return 0, fmt.Errorf("registry.GetBuildingStatsByID(): %w", err)
		}

		if buildingStats.Type == consts.BuildingTypeRobotFactory {
			return float64(buildingStats.Bonuses.BuildSpeed), nil
		}
	}

	zeroLevelFactoryID, err := s.registry.GetBuildingZeroLvlIDByType(consts.BuildingTypeRobotFactory)
	if err != nil {
		return 0, fmt.Errorf("registry.GetBuildingZeroLvlIDByType(): %w", err)
	}

	zeroLevelFactoryStats, err := s.registry.GetBuildingStatsByID(zeroLevelFactoryID)
	if err != nil {
		return 0, fmt.Errorf("registry.GetBuildingStatsByID(): %w", err)
	}

	return float64(zeroLevelFactoryStats.Bonuses.BuildSpeed), nil
}
