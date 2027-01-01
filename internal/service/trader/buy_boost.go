package trader

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/pkg/registry"
)

func (s *Service) buyBoost(ctx context.Context, userID uuid.UUID, planetID uuid.UUID, itemStats registry.TraderItemStats, count uint8) error {
	boostItem, ok := itemStats.Item.(registry.TraderItemBoost)
	if !ok {
		return errors.New("typecast to registry.TraderItemBoost")
	}

	return s.txManager.ExecTraderTx(ctx, func(ctx context.Context, storages TxStorages) error {
		err := s.removeResources(ctx, userID, planetID, multiplyCost(itemStats.Cost, count), storages)
		if err != nil {
			return fmt.Errorf("removeResources(): %w", err)
		}

		err = storages.AddBoost(ctx, userID, models.UserBoost{
			ID:    boostItem.ID,
			Count: boostItem.Count * uint64(count),
		})
		if err != nil {
			return fmt.Errorf("AddBoost(): %w", err)
		}

		return nil
	})
}
