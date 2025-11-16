package store

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/georgysavva/scany/v2/pgxscan"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/tern/v2/migrate"
)

type (
	PgOpts struct {
		Logg                 *slog.Logger
		DSN                  string
		MigrationsFolderPath string
		Queries              *PgQueries
	}

	Pg struct {
		logg    *slog.Logger
		db      *pgxpool.Pool
		queries *PgQueries
	}
)

func NewPgStore(o PgOpts) (Store, error) {
	parsedConfig, err := pgxpool.ParseConfig(o.DSN)
	if err != nil {
		return nil, err
	}

	dbPool, err := pgxpool.NewWithConfig(context.Background(), parsedConfig)
	if err != nil {
		return nil, err
	}

	if err := runMigrations(context.Background(), dbPool, o.MigrationsFolderPath); err != nil {
		return nil, err
	}
	o.Logg.Info("migrations ran successfully")

	return &Pg{
		logg:    o.Logg,
		db:      dbPool,
		queries: o.Queries,
	}, nil
}

func runMigrations(ctx context.Context, dbPool *pgxpool.Pool, migrationsPath string) error {
	const migratorTimeout = 15 * time.Second

	ctx, cancel := context.WithTimeout(ctx, migratorTimeout)
	defer cancel()

	conn, err := dbPool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	migrator, err := migrate.NewMigrator(ctx, conn.Conn(), "schema_version")
	if err != nil {
		return err
	}

	if err := migrator.LoadMigrations(os.DirFS(migrationsPath)); err != nil {
		return err
	}

	if err := migrator.Migrate(ctx); err != nil {
		return err
	}

	return nil
}

func (pg *Pg) Queries() *PgQueries {
	return pg.queries
}

func (pg *Pg) Pool() *pgxpool.Pool {
	return pg.db
}

func (pg *Pg) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return pg.db.Begin(ctx)
}

func (pg *Pg) UpsertValidator(ctx context.Context, tx pgx.Tx, address string, name string, url string) error {
	_, err := tx.Exec(ctx, pg.queries.UpsertValidator, address, name, url)
	return err
}

func (pg *Pg) GetCurrentEpoch(ctx context.Context, tx pgx.Tx) (*ActiveEpoch, error) {
	var epoch ActiveEpoch
	if err := pgxscan.Get(ctx, tx, &epoch, pg.queries.GetCurrentEpoch); err != nil {
		return nil, err
	}
	return &epoch, nil
}

func (pg *Pg) GetAllValidators(ctx context.Context, tx pgx.Tx) ([]Validator, error) {
	var validators []Validator
	if err := pgxscan.Select(ctx, tx, &validators, pg.queries.GetAllValidators); err != nil {
		return nil, err
	}
	return validators, nil
}

func (pg *Pg) InsertEpochTracker(ctx context.Context, tx pgx.Tx, epochNumber uint64) error {
	_, err := tx.Exec(ctx, pg.queries.InsertEpochTracker, epochNumber)
	return err
}

func (pg *Pg) GetLastEpochTracker(ctx context.Context, tx pgx.Tx) (*EpochTracker, error) {
	var tracker EpochTracker
	if err := pgxscan.Get(ctx, tx, &tracker, pg.queries.GetLastEpochTracker); err != nil {
		return nil, err
	}
	return &tracker, nil
}

func (pg *Pg) GetEpochTrackerByNumber(ctx context.Context, tx pgx.Tx, epochNumber uint64) (*EpochTracker, error) {
	var tracker EpochTracker
	if err := pgxscan.Get(ctx, tx, &tracker, pg.queries.GetEpochTrackerByNumber, epochNumber); err != nil {
		return nil, err
	}
	return &tracker, nil
}

func (pg *Pg) InsertDowntimeEvent(ctx context.Context, tx pgx.Tx, validatorID int, epochID int, reason Reason, details string) error {
	_, err := tx.Exec(ctx, pg.queries.InsertDowntimeEvent, validatorID, epochID, reason, details)
	return err
}
