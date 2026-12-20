package onboardinghandlers

import (
	"context"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

type OnboardingService interface {
	GetCurrent(ctx context.Context, userID uuid.UUID, planetID uuid.UUID) (models.UserOnboarding, error)
	Upgrade(ctx context.Context, userID uuid.UUID, planetID uuid.UUID) (models.UserOnboarding, error)
}
