package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type (
	Reason string

	PgQueries struct {
		GetCurrentEpoch         string `query:"get-current-epoch"`
		UpsertValidator         string `query:"upsert-validator"`
		GetAllValidators        string `query:"get-all-validators"`
		InsertEpochTracker      string `query:"insert-epoch-tracker"`
		GetLastEpochTracker     string `query:"get-last-epoch-tracker"`
		GetEpochTrackerByNumber string `query:"get-epoch-tracker-by-number"`
		InsertDowntimeEvent     string `query:"insert-downtime-event"`
	}

	Store interface {
		GetCurrentEpoch(ctx context.Context, tx pgx.Tx) (*ActiveEpoch, error)
		UpsertValidator(ctx context.Context, tx pgx.Tx, address string, name string, url string) error
		GetAllValidators(ctx context.Context, tx pgx.Tx) ([]Validator, error)
		InsertEpochTracker(ctx context.Context, tx pgx.Tx, epochNumber uint64) error
		GetLastEpochTracker(ctx context.Context, tx pgx.Tx) (*EpochTracker, error)
		GetEpochTrackerByNumber(ctx context.Context, tx pgx.Tx, epochNumber uint64) (*EpochTracker, error)
		InsertDowntimeEvent(ctx context.Context, tx pgx.Tx, validatorID int, epochID int, reason Reason, details string) error

		BeginTx(ctx context.Context) (pgx.Tx, error)
		Pool() *pgxpool.Pool
		Queries() *PgQueries
	}

	Validator struct {
		ID      int    `db:"id"`
		Address string `db:"address"`
		Name    string `db:"name"`
		URL     string `db:"url"`
	}

	ActiveEpoch struct {
		EpochID     int       `db:"epoch_id"`
		EpochNumber uint64    `db:"epoch_number"`
		StartTime   time.Time `db:"start_time"`
	}

	EpochTracker struct {
		ID                  int       `db:"id"`
		EpochNumber         uint64    `db:"epoch_number"`
		LastRPCCollectionAt time.Time `db:"last_rpc_collection_at"`
		CreatedAt           time.Time `db:"created_at"`
		UpdatedAt           time.Time `db:"updated_at"`
	}
)

const (
	HTTP_ERROR_DOWN         Reason = "HTTP_ERROR_DOWN"
	NETWORK_ERROR_DOWN      Reason = "NETWORK_ERROR_DOWN"
	LARGE_DELTA_DOWN        Reason = "LARGE_DELTA_DOWN"
	INCORRECT_METADATA_DOWN Reason = "INCORRECT_METADATA_DOWN"
)
