package event

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
)

func (s *EventStorage) DeleteFleetConstructionEvent(ctx context.Context, planetID uuid.UUID) (models.Resources, error) {
	const deleteFleetConstructionEventQuery = `
			UPDATE session_beta.event_fleet_constructions
			SET is_cancelled = true,
				is_finished = true
			WHERE planet_id = $1
				AND NOT is_finished
			RETURNING metal_cost, crystal_cost, gas_cost;
		`

	var resources models.Resources
	fmt.Println(planetID.String())

	err := s.DB.QueryRow(ctx, deleteFleetConstructionEventQuery, planetID).Scan(&resources.Metal, &resources.Crystal, &resources.Gas)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Resources{}, models.ErrEventIsNotScheduled
		}

		return models.Resources{}, fmt.Errorf("DB.QueryRow().Scan(): %w", err)
	}

	return resources, nil
}
