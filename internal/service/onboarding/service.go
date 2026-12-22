package onboarding

import (
	"context"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/pkg/consts"
	"github.com/galaxy-empire-team/bridge-api/pkg/registry"
)

type onboardingStorage interface {
	GetCurrentUserOnboarding(ctx context.Context, userID uuid.UUID) (models.UserOnboarding, error)
	CreateUserOnboarding(ctx context.Context, userOnboarding models.UserOnboarding) error
}

type ratingStorage interface {
	GetUserRating(ctx context.Context, userID uuid.UUID) (uint64, error)
}

type repository interface {
	CheckPlanetOwner(ctx context.Context, userID uuid.UUID, planetID uuid.UUID) error
	RecalcResources(ctx context.Context, userID uuid.UUID, planetID uuid.UUID) error
	GetBuildingByType(ctx context.Context, planetID uuid.UUID, buildingType consts.BuildingType) (registry.BuildingStats, error)
	GetResearchByType(ctx context.Context, userID uuid.UUID, researchType consts.ResearchType) (registry.ResearchStats, error)
	CalculateRatingResourcesScore(spentResources uint64) (scoreResourcesPoints uint64)
}

type registryProvider interface {
	GetOnboardingStageByID(id consts.OnboardingID) (registry.OnboardingStage, error)
	GetInitialOnboardingID() (consts.OnboardingID, error)
	GetBuildingStatsByID(buildingID consts.BuildingID) (registry.BuildingStats, error)
	GetResearchStatsByID(researchID consts.ResearchID) (registry.ResearchStats, error)
}

type TxStorages interface {
	AddResources(ctx context.Context, planetID uuid.UUID, resources models.Resources) error
	AddFleet(ctx context.Context, planetID uuid.UUID, fleetUnit models.FleetUnitCount) error
	CompleteUserOnboarding(ctx context.Context, userOnboarding models.UserOnboarding) error
	CreateUserOnboarding(ctx context.Context, userOnboarding models.UserOnboarding) error
}

type txManager interface {
	ExecOnboardingTx(ctx context.Context, fn func(ctx context.Context, storages TxStorages) error) error
}

type Service struct {
	txManager         txManager
	onboardingStorage onboardingStorage
	ratingStorage     ratingStorage
	repository        repository
	registry          registryProvider
}

func New(txManager txManager, onboardingStorage onboardingStorage, ratingStorage ratingStorage, repository repository, registry registryProvider) *Service {
	return &Service{
		txManager:         txManager,
		onboardingStorage: onboardingStorage,
		ratingStorage:     ratingStorage,
		repository:        repository,
		registry:          registry,
	}
}
