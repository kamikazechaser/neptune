package updater

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (u *Updater) Bootstrap(ctx context.Context) error {
	tx, err := u.store.BeginTx(ctx)
	if err != nil {
		u.logg.Error("failed to begin transaction for bootstrap", "error", err)
		return err
	}
	defer tx.Rollback(ctx)

	// We only need to check if this epoch has already been processed in the internal tracker
	currentEpochFromChain, err := u.chain.GetCurrentEpoch(ctx)
	if err != nil {
		u.logg.Error("failed to get current epoch from chain", "error", err)
		return err
	}

	// Check if tracker already has this epoch
	_, err = u.store.GetEpochTrackerByNumber(ctx, tx, currentEpochFromChain)
	if err == nil {
		u.logg.Info("already bootstrapped for current epoch", "epoch", currentEpochFromChain)
		return tx.Commit(ctx)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	// Run initial collection
	collected, err := u.ProcessEpochUpdate(ctx)
	if err != nil {
		return err
	}

	if collected {
		u.logg.Info("bootstrap completed successfully", "epoch", currentEpochFromChain)
	}

	return nil
}
