package event

import (
	"context"
	"fmt"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func (s *EventStorage) CreateBuildingEvent(ctx context.Context, buildEvent models.BuildEvent) error {
	const setBuildLvlQuery = `
		INSERT INTO session_beta.event_buildings (
			planet_id,
			building_id, 
			started_at,
			finished_at,
			is_cancelled,
			is_finished
		)
		SELECT
			$1,    -- planet_id
			$2,    -- building_id
			$3,    -- started_at
			$4,    -- finished_at
			$5,    -- is_cancelled
			$6     -- is_finished
		WHERE NOT EXISTS (
			SELECT 1
			FROM session_beta.event_buildings
			WHERE planet_id = $1
				AND building_id = $2
				AND NOT is_finished
		);
		`

	cmd, err := s.DB.Exec(ctx, setBuildLvlQuery,
		buildEvent.PlanetID,
		buildEvent.BuildingID,
		buildEvent.StartedAt,
		buildEvent.FinishedAt,
		buildEvent.IsCanceled,
		buildEvent.IsFinished,
	)
	if err != nil {
		return fmt.Errorf("DB.Exec(): %w", err)
	}

	if cmd.RowsAffected() == 0 {
		return models.ErrEventIsAlreadyScheduled
	}

	return nil
}
