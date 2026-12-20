package onboardinghandlers

import (
	"github.com/samber/lo"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func toCurrentOnboardingResponse(current models.UserOnboarding) CurrentOnboardingResponse {
	return CurrentOnboardingResponse{
		ID: current.OnboardingID,
		Progress: lo.Map(current.Progress, func(task models.OnboardingTaskProgress, _ int) OnboardingTaskResponse {
			return OnboardingTaskResponse{
				Type:         task.Type,
				ID:           task.ID,
				Count:        task.Count,
				CurrentCount: task.CurrentCount,
				Action:       task.Action,
				IsCompleted:  task.IsCompleted,
			}
		}),
		StartedAt:   current.StartedAt.UTC(),
		CompletedAt: current.CompletedAt.UTC(),
		UpdatedAt:   current.UpdatedAt.UTC(),
	}
}
