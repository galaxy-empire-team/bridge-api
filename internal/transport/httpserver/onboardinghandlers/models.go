package onboardinghandlers

import (
	"time"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/bridge-api/pkg/consts"
)

type ErrorResponse struct {
	Err string `json:"err"`
}

type CurrentOnboardingRequest struct {
	PlanetID uuid.UUID `json:"planetID"`
}

type CurrentOnboardingResponse struct {
	ID          consts.OnboardingID      `json:"id"`
	Progress    []OnboardingTaskResponse `json:"progress"`
	StartedAt   time.Time                `json:"startedAt"`
	CompletedAt time.Time                `json:"completedAt,omitzero"`
	UpdatedAt   time.Time                `json:"updatedAt"`
}

type OnboardingTaskResponse struct {
	Type         consts.OnboardingTaskType   `json:"type"`
	ID           uint64                      `json:"id,omitempty"`
	Count        uint64                      `json:"count,omitempty"`
	CurrentCount uint64                      `json:"currentCount,omitempty"`
	Action       consts.OnboardingTypeAction `json:"action,omitempty"`
	IsCompleted  bool                        `json:"isCompleted"`
}
