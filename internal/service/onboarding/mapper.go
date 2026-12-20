package onboarding

import (
	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/pkg/registry"
)

func (s *Service) mapRegistryTasksToUserTasks(stage registry.OnboardingStage) []models.OnboardingTaskProgress {
	tasks := make([]models.OnboardingTaskProgress, 0, len(stage.Tasks))
	for _, task := range stage.Tasks {
		tasks = append(tasks, models.OnboardingTaskProgress{
			Type:   task.Type,
			ID:     task.ID,
			Count:  task.Count,
			Action: task.Action,
		})
	}

	return tasks
}
