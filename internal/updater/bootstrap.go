package updater

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (u *Updater) Bootstrap(ctx context.Context) error {
	tx, err := u.store.BeginTx(ctx)
	if err != nil {
		u.logg.Error("failed to begin transaction for bootstrap", "error", err)
		return err
	}
	defer tx.Rollback(ctx)

	currentEpoch, err := u.store.GetCurrentEpoch(ctx, tx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			currentEpochFromChain, err := u.chain.GetCurrentEpoch(ctx)
			if err != nil {
				u.logg.Error("failed to get current epoch from chain", "error", err)
				return err
			}

			u.logg.Info("setting current epoch in store", "epoch", currentEpochFromChain)
			_, err = u.store.CreateEpoch(ctx, tx, currentEpochFromChain, time.Now())
			if err != nil {
				u.logg.Error("failed to set current epoch in store", "error", err)
				return err
			}

			if err := u.upsertValidatorsForEpoch(ctx, tx, currentEpochFromChain); err != nil {
				return err
			}

			if err := tx.Commit(ctx); err != nil {
				u.logg.Error("failed to commit bootstrap transaction", "error", err)
				return err
			}

			u.logg.Info("bootstrap completed successfully", "epoch", currentEpochFromChain)
			return nil
		}
		u.logg.Error("failed to get current epoch from store", "error", err)
		return err
	}

	currentEpochFromChain, err := u.chain.GetCurrentEpoch(ctx)
	if err != nil {
		u.logg.Error("failed to get current epoch from chain", "error", err)
		return err
	}

	if currentEpochFromChain > currentEpoch.EpochNumber {
		// generally a critical error but we proceed and rely on manual intervention
		u.logg.Error("mismatch between store and chain current epoch",
			"store_epoch", currentEpoch.EpochNumber,
			"chain_epoch", currentEpochFromChain,
		)
	}

	u.logg.Info("skipping bootstrap current epoch already set in store", "epoch", currentEpoch.EpochNumber)
	return tx.Commit(ctx)
}
