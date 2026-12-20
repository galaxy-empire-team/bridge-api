package txmanager

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/galaxy-empire-team/bridge-api/internal/db"
	repository "github.com/galaxy-empire-team/bridge-api/internal/repository"
	eventservice "github.com/galaxy-empire-team/bridge-api/internal/service/event"
	missionservice "github.com/galaxy-empire-team/bridge-api/internal/service/mission"
	onboardingservice "github.com/galaxy-empire-team/bridge-api/internal/service/onboarding"
	planetservice "github.com/galaxy-empire-team/bridge-api/internal/service/planet"
	traderservice "github.com/galaxy-empire-team/bridge-api/internal/service/trader"
)

type TxManager struct {
	pool *db.ConnPool
}

func New(connPool *db.ConnPool) *TxManager {
	return &TxManager{pool: connPool}
}

// ExecEventTx implemets methods required by event service. I decided to copy func for each service
// insted of making factories or use empty interfaces.
func (m *TxManager) ExecEventTx(
	ctx context.Context,
	handler func(ctx context.Context, storages eventservice.TxStorages) error,
) error {
	return m.exec(ctx, func(tx pgx.Tx) error {
		return handler(ctx, newEventStorageSet(tx))
	})
}

// ExecMissionTx implemets methods required by mission service. I decided to copy func for each service
// insted of making factories or use empty interfaces.
func (m *TxManager) ExecMissionTx(
	ctx context.Context,
	handler func(ctx context.Context, storages missionservice.TxStorages) error,
) error {
	return m.exec(ctx, func(tx pgx.Tx) error {
		return handler(ctx, newPlanetMissionStorageSet(tx))
	})
}

// ExecPlanetTx implemets methods required by planet service. I decided to copy func for each service
// insted of making factories or use empty interfaces.
func (m *TxManager) ExecPlanetTx(
	ctx context.Context,
	handler func(ctx context.Context, storages planetservice.TxStorages) error,
) error {
	return m.exec(ctx, func(tx pgx.Tx) error {
		return handler(ctx, newPlanetStorageSet(tx))
	})
}

// ExecOnboardingTx implemets methods required by onboarding service. I decided to copy func for each service
// insted of making factories or use empty interfaces.
func (m *TxManager) ExecOnboardingTx(
	ctx context.Context,
	handler func(ctx context.Context, storages onboardingservice.TxStorages) error,
) error {
	return m.exec(ctx, func(tx pgx.Tx) error {
		return handler(ctx, newOnboardingStorageSet(tx))
	})
}

// ExecTraderTx implemets methods required by trader service. I decided to copy func for each service
// insted of making factories or use empty interfaces.
func (m *TxManager) ExecTraderTx(
	ctx context.Context,
	handler func(ctx context.Context, storages traderservice.TxStorages) error,
) error {
	return m.exec(ctx, func(tx pgx.Tx) error {
		return handler(ctx, newTraderStorageSet(tx))
	})
}

// ExecResourceRepoTx implemets methods required by resource repository. I decided to copy func for each service
// insted of making factories or use empty interfaces.
func (m *TxManager) ExecResourceRepoTx(
	ctx context.Context,
	handler func(ctx context.Context, storages repository.TxStorages) error,
) error {
	return m.exec(ctx, func(tx pgx.Tx) error {
		return handler(ctx, newPlanetResearchStorageSet(tx))
	})
}

func (m *TxManager) exec(
	ctx context.Context,
	handler func(tx pgx.Tx) error,
) (err error) {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("pool.Begin(): %w", err)
	}

	defer func() {
		rollbackErr := tx.Rollback(ctx)

		if rollbackErr == nil || errors.Is(rollbackErr, pgx.ErrTxClosed) {
			return
		}

		if err != nil {
			err = fmt.Errorf("%w; tx.Rollback(): %w", err, rollbackErr)

			return
		}

		err = fmt.Errorf("tx.Rollback(): %w", rollbackErr)
	}()

	err = handler(tx)
	if err != nil {
		return fmt.Errorf("handler(): %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("tx.Commit(): %w", err)
	}

	return nil
}
