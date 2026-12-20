package models

import "errors"

var (
	// User errors.
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidLogin      = errors.New("invalid login")
	ErrUserNotFound      = errors.New("user not found")
	ErrUserNotInRating   = errors.New("user not in rating")

	// Onboarding errors.
	ErrOnboardingNotFound             = errors.New("onboarding not found")
	ErrOnboardingTasksNotCompleted    = errors.New("onboarding tasks not completed")
	ErrOnboardingStageMaxLevelReached = errors.New("onboarding stage max level reached")

	// Planet errors.
	ErrCapitolAlreadyExists            = errors.New("capitol planet already exists")
	ErrCapitolNotFound                 = errors.New("capitol planet not found")
	ErrPlanetCoordinatesAlreadyTaken   = errors.New("planet coordinates already taken")
	ErrBuildingMaxLevelReached         = errors.New("building has reached max level")
	ErrBuildingInvalidLevel            = errors.New("invalid building level")
	ErrBuildTypeInvalid                = errors.New("invalid building type")
	ErrBuildingNotFound                = errors.New("building not found on planet")
	ErrNotEnoughResources              = errors.New("not enough resources")
	ErrNoDebrisFound                   = errors.New("no debris found")
	ErrEventIsAlreadyScheduled         = errors.New("event is already scheduled")
	ErrEventIsNotScheduled             = errors.New("event is not scheduled")
	ErrTooManyBuildingsInProgress      = errors.New("too many buildings are already in progress")
	ErrNoPlanetsFound                  = errors.New("no planets found for user")
	ErrPlanetNotFound                  = errors.New("planet not found")
	ErrFleetNotFound                   = errors.New("fleet not found")
	ErrBuildingAlreadyExists           = errors.New("building already exists on planet")
	ErrFleetConstructionInProgress     = errors.New("fleet construction is already in progress")
	ErrInvalidFleetConstructionRequest = errors.New("invalid fleet construction request")
	ErrNoPlanetIDProvided              = errors.New("no planet ID provided")
	ErrNoUserIDProvided                = errors.New("no user ID provided")
	ErrBoostNotFound                   = errors.New("boost not found")
	ErrNotEnoughBoosts                 = errors.New("not enough boosts")
	ErrUserAlreadyHasBuilding          = errors.New("user already has building of this type")
	ErrMoonNotFound                    = errors.New("moon not found")
	ErrMoonAlreadyExists               = errors.New("moon already exists")
	ErrNotEnoughMatter                 = errors.New("not enough matter")
	ErrNotEnoughDoreye                 = errors.New("not enough doreye")
	ErrUnknownTraderItemType           = errors.New("unknown trader item type")
	ErrTraderItemNotImplemented        = errors.New("trader item type not implemented")

	// Mission errors.
	ErrColonizePlanetAlreadyExists        = errors.New("planet already exists at the target coordinates")
	ErrPlanetDoesNotBelongToUser          = errors.New("the planet does not belong to the user")
	ErrFleetIDNotExists                   = errors.New("fleet unit with given ID does not exist")
	ErrNotEnoughFleetUnits                = errors.New("not enough fleet units on planet")
	ErrInvalidInput                       = errors.New("request fleet has invalid stuct or data")
	ErrInvalidShipTypeForSpyMission       = errors.New("invalid ship type for spy mission")
	ErrTransportCargoExceedsFleetCapacity = errors.New("transport cargo exceeds fleet capacity")
	ErrFleetCannotBeEmpty                 = errors.New("fleet cannot be empty for attack mission")
	ErrInvalidShipTypeForRecycleMission   = errors.New("invalid ship type for recycle mission")
	ErrColonizationNotAvailable           = errors.New("colonization not available")
	ErrInvalidShipTypeForColonization     = errors.New("invalid ship type for colonization")
	ErrDuplicateFleetUnitID               = errors.New("duplicate fleet unit ID")
	ErrFleetUnitCountCannotBeZero         = errors.New("fleet unit count cannot be zero")
	ErrMissionNotFound                    = errors.New("mission not found")
	ErrMissionIsReturning                 = errors.New("mission is already returning")
	ErrCargoIsNotEmpty                    = errors.New("cargo is not empty")
	ErrMistNotFound                       = errors.New("mist not found")
	ErrNPCCooldownNotExpired              = errors.New("NPC cooldown not expired")
	ErrNPCMissionAlreadyExists            = errors.New("NPC mission already exists")
	ErrPlanetAttackedCooldownNotExpired   = errors.New("planet attacked cooldown not expired")

	// Research errors.
	ErrResearchInProgress     = errors.New("research is already in progress")
	ErrUserHasNotResearch     = errors.New("user has not research id to upgrade")
	ErrUserAlreadyHasResearch = errors.New("user already has research of this type")
)
