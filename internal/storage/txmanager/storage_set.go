package txmanager

import (
	"github.com/jackc/pgx/v5"

	eventstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/event"
	missionstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/mission"
	onboardingstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/onboarding"
	planetstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/planet"
	researchstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/research"
)

// I don't want to write boilerplate stuff, embed all storages ^_^.
type planetMissionStorageSet struct {
	*planetstorage.PlanetStorage
	*missionstorage.MissionStorage
}

func newPlanetMissionStorageSet(tx pgx.Tx) planetMissionStorageSet {
	return planetMissionStorageSet{
		PlanetStorage:  planetstorage.New(tx),
		MissionStorage: missionstorage.New(tx),
	}
}

type planetResearchStorageSet struct {
	*planetstorage.PlanetStorage
	*researchstorage.ResearchStorage
}

func newPlanetResearchStorageSet(tx pgx.Tx) planetResearchStorageSet {
	return planetResearchStorageSet{
		PlanetStorage:   planetstorage.New(tx),
		ResearchStorage: researchstorage.New(tx),
	}
}

type eventStorageSet struct {
	*planetstorage.PlanetStorage
	*eventstorage.EventStorage
}

func newEventStorageSet(tx pgx.Tx) eventStorageSet {
	return eventStorageSet{
		PlanetStorage: planetstorage.New(tx),
		EventStorage:  eventstorage.New(tx),
	}
}

type planetStorageSet struct {
	*planetstorage.PlanetStorage
}

func newPlanetStorageSet(tx pgx.Tx) planetStorageSet {
	return planetStorageSet{
		PlanetStorage: planetstorage.New(tx),
	}
}

type onboardingStorageSet struct {
	*planetstorage.PlanetStorage
	*onboardingstorage.OnboardingStorage
}

func newOnboardingStorageSet(tx pgx.Tx) onboardingStorageSet {
	return onboardingStorageSet{
		PlanetStorage:     planetstorage.New(tx),
		OnboardingStorage: onboardingstorage.New(tx),
	}
}

type traderStorageSet struct {
	*planetstorage.PlanetStorage
	*eventstorage.EventStorage
}

func newTraderStorageSet(tx pgx.Tx) traderStorageSet {
	return traderStorageSet{
		PlanetStorage: planetstorage.New(tx),
		EventStorage:  eventstorage.New(tx),
	}
}
