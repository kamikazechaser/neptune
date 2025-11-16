package updater

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/grassrootseconomics/ethutils"
	"github.com/jackc/pgx/v5"
	"github.com/kamikazechaser/neptune/internal/chain"
	"github.com/kamikazechaser/neptune/internal/metadata"
	"github.com/kamikazechaser/neptune/internal/store"
)

type (
	UpdaterOpts struct {
		Store          store.Store
		Chain          *chain.Chain
		Logg           *slog.Logger
		MetadataClient *metadata.MetadataClient
	}

	Updater struct {
		store          store.Store
		chain          *chain.Chain
		logg           *slog.Logger
		metadataClient *metadata.MetadataClient
	}

	ServerInfo struct {
		Address common.Address
		Name    string
		RPCURL  string
	}
)

const RPC_URL = "RPC_URL"

var (
	ErrEpochMismatch = errors.New("epoch mismatch between chain and store")
)

func NewUpdater(o UpdaterOpts) *Updater {
	return &Updater{
		store:          o.Store,
		chain:          o.Chain,
		logg:           o.Logg,
		metadataClient: o.MetadataClient,
	}
}

func (u *Updater) CollectRPC(ctx context.Context) ([]ServerInfo, error) {
	accounts, err := u.chain.GetElectedAccounts(ctx)
	if err != nil {
		u.logg.Error("failed to get elected accounts", "error", err)
		return nil, err
	}
	u.logg.Debug("elected accounts retrieved", "count", len(accounts))

	metdataURLs, err := u.chain.GetMetadataURLsBatched(ctx, accounts)
	if err != nil {
		u.logg.Error("failed to get metadata URLs", "error", err)
		return nil, err
	}
	u.logg.Info("metadata URLs retrieved", "count", len(metdataURLs))

	names, err := u.chain.GetNamesBatched(ctx, accounts)
	if err != nil {
		u.logg.Error("failed to get names", "error", err)
		return nil, err
	}
	u.logg.Info("names retrieved", "count", len(names))

	metadataResults := u.metadataClient.FetchMetadata(ctx, metdataURLs)

	var serverInfos []ServerInfo

	for i, result := range metadataResults {
		if result.Error != nil {
			u.logg.Error("failed to fetch metadata", "url", result.URL, "address", accounts[i].Hex(), "error", result.Error)
			continue
		}
		for _, claim := range result.Metadata.Claims {
			if claim.Type != RPC_URL {
				continue
			}
			if claim.RPCURL == "" {
				u.logg.Warn("empty RPC URL in claim", "address", result.Metadata.Meta.Address, "url", result.URL)
			}
			if names[i] == "" {
				names[i] = result.Metadata.Meta.Address
			}
			serverInfos = append(serverInfos, ServerInfo{
				Address: ethutils.HexToAddress(result.Metadata.Meta.Address),
				Name:    names[i],
				RPCURL:  claim.RPCURL,
			})
		}
	}
	u.logg.Info("server infos collected", "count", len(serverInfos))
	return serverInfos, nil
}

func (u *Updater) upsertValidatorsOnly(ctx context.Context, tx pgx.Tx) (int, error) {
	collectedRPCs, err := u.CollectRPC(ctx)
	if err != nil {
		u.logg.Error("failed to collect RPCs", "error", err)
		return 0, err
	}
	for _, serverInfo := range collectedRPCs {
		if err := u.store.UpsertValidator(ctx, tx, serverInfo.Address.Hex(), serverInfo.Name, serverInfo.RPCURL); err != nil {
			u.logg.Error("failed to upsert validator", "address", serverInfo.Address.Hex(), "error", err)
			return 0, err
		}
	}
	u.logg.Info("validators upserted (only)", "count", len(collectedRPCs))
	return len(collectedRPCs), nil
}

func (u *Updater) ProcessEpochUpdate(ctx context.Context) (bool, error) {
	tx, err := u.store.BeginTx(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	currentEpochNumber, err := u.chain.GetCurrentEpoch(ctx)
	if err != nil {
		return false, err
	}

	_, err = u.store.GetEpochTrackerByNumber(ctx, tx, currentEpochNumber)
	if err == nil {
		u.logg.Info("epoch already processed", "epoch", currentEpochNumber)
		return false, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}

	collectedCount, err := u.upsertValidatorsOnly(ctx, tx)
	if err != nil {
		return false, err
	}

	if err := u.store.InsertEpochTracker(ctx, tx, currentEpochNumber); err != nil {
		return false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}

	u.logg.Info("epoch RPC collection completed", "epoch", currentEpochNumber, "validators", collectedCount)
	return true, nil
}

func (u *Updater) CheckFallbackTrigger(ctx context.Context) (bool, error) {
	tx, err := u.store.BeginTx(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	lastTracker, err := u.store.GetLastEpochTracker(ctx, tx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true, tx.Commit(ctx)
		}
		return false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}

	hoursSinceLastCollection := time.Since(lastTracker.LastRPCCollectionAt).Hours()
	if hoursSinceLastCollection < 24 {
		return false, nil
	}

	currentEpochNumber, err := u.chain.GetCurrentEpoch(ctx)
	if err != nil {
		return false, err
	}
	if currentEpochNumber > lastTracker.EpochNumber {
		u.logg.Warn("fallback trigger activated",
			"hours_since_last", hoursSinceLastCollection,
			"last_epoch", lastTracker.EpochNumber,
			"current_epoch", currentEpochNumber)
		return true, nil
	}

	u.logg.Info("24hr threshold passed but epoch unchanged",
		"hours_since_last", hoursSinceLastCollection,
		"current_epoch", currentEpochNumber)
	return false, nil
}

func (u *Updater) StartFallbackLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			u.logg.Info("fallback loop shutting down")
			return
		case <-ticker.C:
			shouldRun, err := u.CheckFallbackTrigger(ctx)
			if err != nil {
				u.logg.Error("fallback check failed", "error", err)
				continue
			}
			if !shouldRun {
				continue
			}
			collected, err := u.ProcessEpochUpdate(ctx)
			if err != nil {
				u.logg.Error("fallback epoch update failed", "error", err)
				continue
			}
			if collected {
				u.logg.Info("fallback epoch update completed successfully")
			}
		}
	}
}
