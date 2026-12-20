package registry

import (
	"fmt"
	"math"

	"github.com/galaxy-empire-team/bridge-api/pkg/consts"
)

func (r *Registry) GetInitialOnboardingID() (consts.OnboardingID, error) {
	if len(r.onboardingStages) == 0 {
		return 0, fmt.Errorf("%w: initial onboarding id", ErrNotFound)
	}

	initialOnboardingID := consts.OnboardingID(math.MaxUint8)
	for id := range r.onboardingStages {
		initialOnboardingID = min(initialOnboardingID, id)
	}

	return initialOnboardingID, nil
}
