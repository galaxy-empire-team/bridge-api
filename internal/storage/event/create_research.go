package event

import (
	"context"
	"fmt"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func (s *EventStorage) CreateResearchEvent(ctx context.Context, researchEvent models.ResearchEvent) error {
	const createResearchEventQuery = `
		INSERT INTO session_beta.event_researches (
			user_id,
			research_id, 
			started_at,
			finished_at,
			is_cancelled,
			is_finished
		) VALUES (
			$1,    -- user_id
			$2,    -- research_id
			$3,    -- started_at
			$4,    -- finished_at
			$5,    -- is_cancelled
			$6     -- is_finished
		);
		`

	_, err := s.DB.Exec(ctx, createResearchEventQuery,
		researchEvent.UserID,
		researchEvent.ResearchID,
		researchEvent.StartedAt,
		researchEvent.FinishedAt,
		researchEvent.IsCanceled,
		researchEvent.IsFinished,
	)
	if err != nil {
		return fmt.Errorf("DB.Exec(): %w", err)
	}

	return nil
}
