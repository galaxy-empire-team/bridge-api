package models

import (
	"time"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/bridge-api/pkg/consts"
)

type UserOnboarding struct {
	UserID       uuid.UUID
	OnboardingID consts.OnboardingID
	Progress     []OnboardingTaskProgress
	StartedAt    time.Time
	CompletedAt  time.Time
	UpdatedAt    time.Time
}

type OnboardingTaskProgress struct {
	Type         consts.OnboardingTaskType
	ID           uint64
	Action       consts.OnboardingTypeAction
	Count        uint64
	CurrentCount uint64
	IsCompleted  bool
}
