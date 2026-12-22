package onboarding

import "github.com/galaxy-empire-team/bridge-api/pkg/consts"

type progress struct {
	Tasks []taskProgress `json:"tasks"`
}

type taskProgress struct {
	Type         consts.OnboardingTaskType   `json:"type"`
	ID           uint64                      `json:"id,omitempty"`
	Count        uint64                      `json:"count,omitempty"`
	CurrentCount uint64                      `json:"current_count,omitempty"`
	Action       consts.OnboardingTypeAction `json:"action,omitempty"`
	IsCompleted  bool                        `json:"is_completed,omitempty"`
}
