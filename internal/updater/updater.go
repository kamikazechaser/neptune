package updater

import (
	"context"
	"errors"
	"log/slog"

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
			// This is generally a critical error and needs intervention, however, we don't stop the whole process
			u.logg.Error("failed to fetch metadata", "url", result.URL, "address", accounts[i].Hex(), "error", result.Error)
			continue
		} else {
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
	}
	u.logg.Info("server infos collected", "count", len(serverInfos))
	return serverInfos, nil
}

func (u *Updater) upsertValidatorsForEpoch(ctx context.Context, tx pgx.Tx, epochNumber uint64) error {
	collectedRPCs, err := u.CollectRPC(ctx)
	if err != nil {
		u.logg.Error("failed to collect RPCs", "error", err)
		return err
	}

	for _, serverInfo := range collectedRPCs {
		if err := u.store.UpsertValidator(ctx, tx, serverInfo.Address.Hex(), serverInfo.Name, serverInfo.RPCURL); err != nil {
			u.logg.Error("failed to upsert validator", "address", serverInfo.Address.Hex(), "error", err)
			return err
		}

		if err := u.store.InsertValidatorEpoch(ctx, tx, serverInfo.Address.Hex(), epochNumber); err != nil {
			u.logg.Error("failed to insert validator epoch", "address", serverInfo.Address.Hex(), "epoch", epochNumber, "error", err)
			return err
		}
	}

	u.logg.Info("validators upserted for epoch", "epoch", epochNumber, "count", len(collectedRPCs))
	return nil
}

func (u *Updater) CompleteEpochProcess(ctx context.Context) error {
	tx, err := u.store.BeginTx(ctx)
	if err != nil {
		u.logg.Error("failed to begin transaction for bootstrap", "error", err)
		return err
	}
	defer tx.Rollback(ctx)

	tbcClosedEpoch, err := u.store.GetCurrentEpoch(ctx, tx)
	if err != nil {
		u.logg.Error("failed to get current epoch", "error", err)
		return err
	}

	if err := u.store.CloseEpoch(ctx, tx); err != nil {
		u.logg.Error("failed to close epoch", "error", err)
		return err
	}

	closedEpochInfo, err := u.store.GetClosedEpochInfo(ctx, tx, tbcClosedEpoch.EpochNumber)
	if err != nil {
		u.logg.Error("failed to get closed epoch info", "error", err)
		return err
	}

	if err := u.store.UpdateEpochDuration(ctx, tx, closedEpochInfo.DurationMinutes, closedEpochInfo.EpochID); err != nil {
		u.logg.Error("failed to update epoch duration", "error", err)
		return err
	}

	if err := u.store.InsertEpochStats(ctx, tx, closedEpochInfo.EpochID, closedEpochInfo.DurationMinutes); err != nil {
		u.logg.Error("failed to insert epoch stats", "error", err)
		return err
	}

	newEpochNumber, err := u.chain.GetCurrentEpoch(ctx)
	if err != nil {
		u.logg.Error("failed to get current epoch from chain", "error", err)
		return err
	}

	if newEpochNumber != tbcClosedEpoch.EpochNumber+1 {
		u.logg.Error("epoch number mismatch", "expected", tbcClosedEpoch.EpochNumber+1, "got", newEpochNumber)
		return ErrEpochMismatch
	}

	_, err = u.store.CreateEpoch(ctx, tx, newEpochNumber, closedEpochInfo.EndTime)
	if err != nil {
		u.logg.Error("failed to create new epoch", "error", err)
		return err
	}

	if err := u.upsertValidatorsForEpoch(ctx, tx, newEpochNumber); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		u.logg.Error("failed to commit epoch completion transaction", "error", err)
		return err
	}

	return nil
}
