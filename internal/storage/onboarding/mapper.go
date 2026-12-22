package onboarding

import (
	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func toProgress(tasks []models.OnboardingTaskProgress) progress {
	storedTasks := make([]taskProgress, 0, len(tasks))
	for _, task := range tasks {
		storedTasks = append(storedTasks, taskProgress{
			Type:         task.Type,
			ID:           task.ID,
			Count:        task.Count,
			CurrentCount: task.CurrentCount,
			Action:       task.Action,
			IsCompleted:  task.IsCompleted,
		})
	}

	return progress{Tasks: storedTasks}
}

func fromProgress(p progress) []models.OnboardingTaskProgress {
	tasks := make([]models.OnboardingTaskProgress, 0, len(p.Tasks))
	for _, task := range p.Tasks {
		tasks = append(tasks, models.OnboardingTaskProgress{
			Type:         task.Type,
			ID:           task.ID,
			Count:        task.Count,
			CurrentCount: task.CurrentCount,
			Action:       task.Action,
			IsCompleted:  task.IsCompleted,
		})
	}

	return tasks
}
