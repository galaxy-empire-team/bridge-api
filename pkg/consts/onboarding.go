package consts

type OnboardingID uint8

func (o OnboardingID) ToUint8() uint8 {
	return uint8(o)
}

type OnboardingTaskType string
type OnboardingTypeAction string

const (
	OnboardingTaskTypeBuild      OnboardingTaskType = "build"
	OnboardingTaskTypeBuildFleet OnboardingTaskType = "build_fleet"
	OnboardingTaskTypeTech       OnboardingTaskType = "tech"
	OnboardingTaskTypeMission    OnboardingTaskType = "mission"

	OnboardingTypeActionSpy      OnboardingTypeAction = "spy"
	OnboardingTypeActionAttack   OnboardingTypeAction = "attack"
	OnboardingTypeActionMist     OnboardingTypeAction = "mist"
	OnboardingTypeActionColonize OnboardingTypeAction = "colonize"
)
