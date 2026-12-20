package registry

import (
	"fmt"

	"github.com/galaxy-empire-team/bridge-api/pkg/consts"
)

func (r *Registry) GetOnboardingStageByID(id consts.OnboardingID) (OnboardingStage, error) {
	onboardingStage, exists := r.onboardingStages[id]
	if !exists {
		return OnboardingStage{}, fmt.Errorf("%w: id %d", ErrNotFound, id)
	}

	return onboardingStage, nil
}
