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

func (pg *Pg) GetLastEpochNumber(ctx context.Context, tx pgx.Tx) (int, error) {
	var lastEpochNumber int
	err := tx.QueryRow(ctx, pg.queries.GetLastEpochNumber).Scan(&lastEpochNumber)
	if err != nil {
		return 0, err
	}
	return lastEpochNumber, nil
}

func (pg *Pg) GetLastAvailableEpochNumber(ctx context.Context, tx pgx.Tx) (int, error) {
	var lastEpochNumber int
	err := tx.QueryRow(ctx, pg.queries.GetLastAvailableEpochNumber).Scan(&lastEpochNumber)
	if err != nil {
		return 0, err
	}
	return lastEpochNumber, nil
}

func (pg *Pg) CreateEpoch(ctx context.Context, tx pgx.Tx, epochNumber uint64, startTime time.Time) (int, error) {
	var epochID int
	err := tx.QueryRow(ctx, pg.queries.CreateEpoch, epochNumber, startTime).Scan(&epochID)
	if err != nil {
		return 0, err
	}
	return epochID, nil
}

func (pg *Pg) GetValidatorIds(ctx context.Context, tx pgx.Tx, addresses []string) ([]ValidatorIDMap, error) {
	var validators []ValidatorIDMap
	if err := pgxscan.Select(ctx, tx, &validators, pg.queries.GetValidatorIds, addresses); err != nil {
		return nil, err
	}
	return validators, nil
}

func (pg *Pg) InsertValidatorEpoch(ctx context.Context, tx pgx.Tx, validatorAddress string, epochNumber uint64) error {
	_, err := tx.Exec(ctx, pg.queries.InsertValidatorEpoch, validatorAddress, epochNumber)
	return err
}

func (pg *Pg) CloseEpoch(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, pg.queries.CloseEpoch)
	return err
}

func (pg *Pg) GetClosedEpochInfo(ctx context.Context, tx pgx.Tx, epochNumber uint64) (*EpochInfo, error) {
	var info EpochInfo
	if err := pgxscan.Get(ctx, tx, &info, pg.queries.GetClosedEpochInfo, epochNumber); err != nil {
		return nil, err
	}
	return &info, nil
}

func (pg *Pg) UpdateEpochDuration(ctx context.Context, tx pgx.Tx, durationMinutes int, epochID int) error {
	_, err := tx.Exec(ctx, pg.queries.UpdateEpochDuration, durationMinutes, epochID)
	return err
}

func (pg *Pg) InsertEpochStats(ctx context.Context, tx pgx.Tx, epochID int, durationMinutes int) error {
	_, err := tx.Exec(ctx, pg.queries.InsertEpochStats, epochID, durationMinutes)
	return err
}

func (pg *Pg) GetCurrentEpochValidators(ctx context.Context, tx pgx.Tx) ([]CurrentEpochValidator, error) {
	var validators []CurrentEpochValidator
	if err := pgxscan.Select(ctx, tx, &validators, pg.queries.GetCurrentEpochValidators); err != nil {
		return nil, err
	}
	return validators, nil
}

func (pg *Pg) InsertDowntimeEvent(ctx context.Context, tx pgx.Tx, validatorID int, epochID int, reason Reason, details string) error {
	_, err := tx.Exec(ctx, pg.queries.InsertDowntimeEvent, validatorID, epochID, reason, details)
	return err
}

func (pg *Pg) GetEpochReport(ctx context.Context, tx pgx.Tx, epochNumber int) ([]EpochReport, error) {
	var reports []EpochReport
	if err := pgxscan.Select(ctx, tx, &reports, pg.queries.GetEpochReport, epochNumber); err != nil {
		return nil, err
	}
	return reports, nil
}

func (pg *Pg) GetWeeklyReport(ctx context.Context, tx pgx.Tx, startEpoch int, endEpoch int) ([]WeeklyReport, error) {
	var reports []WeeklyReport
	if err := pgxscan.Select(ctx, tx, &reports, pg.queries.GetWeeklyReport, startEpoch, endEpoch); err != nil {
		return nil, err
	}
	return reports, nil
}

func (pg *Pg) GetWeeklyReportDetails(ctx context.Context, tx pgx.Tx, startEpoch int, endEpoch int) ([]WeeklyReportDetails, error) {
	var reports []WeeklyReportDetails
	if err := pgxscan.Select(ctx, tx, &reports, pg.queries.GetWeeklyReportDetails, startEpoch, endEpoch); err != nil {
		return nil, err
	}
	return reports, nil
}
