package onboarding

import (
	"github.com/galaxy-empire-team/bridge-api/internal/db"
)

type OnboardingStorage struct {
	DB db.DB
}

func New(db db.DB) *OnboardingStorage {
	return &OnboardingStorage{
		DB: db,
	}
}
