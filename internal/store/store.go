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
		GetCurrentEpoch           string `query:"get-current-epoch"`
		GetLastEpochNumber        string `query:"get-last-epoch-number"`
		CreateEpoch               string `query:"create-epoch"`
		UpsertValidator           string `query:"upsert-validator"`
		GetValidatorIds           string `query:"get-validator-ids"`
		InsertValidatorEpoch      string `query:"insert-validator-epoch"`
		CloseEpoch                string `query:"close-epoch"`
		GetClosedEpochInfo        string `query:"get-closed-epoch-info"`
		UpdateEpochDuration       string `query:"update-epoch-duration"`
		InsertEpochStats          string `query:"insert-epoch-stats"`
		GetCurrentEpochValidators string `query:"get-current-epoch-validators"`
		InsertDowntimeEvent       string `query:"insert-downtime-event"`
		GetEpochReport            string `query:"get-epoch-report"`
		GetWeeklyReport           string `query:"get-weekly-report"`
		GetWeeklyReportDetails    string `query:"get-weekly-report-details"`
	}

	Store interface {
		GetCurrentEpoch(ctx context.Context, tx pgx.Tx) (*ActiveEpoch, error)
		// GetLastEpochNumber(ctx context.Context, tx pgx.Tx) (int, error)
		CreateEpoch(ctx context.Context, tx pgx.Tx, epochNumber uint64, startTime time.Time) (int, error)
		UpsertValidator(ctx context.Context, tx pgx.Tx, address string, name string, url string) error
		GetValidatorIds(ctx context.Context, tx pgx.Tx, addresses []string) ([]ValidatorIDMap, error)
		InsertValidatorEpoch(ctx context.Context, tx pgx.Tx, validatorAddress string, epochNumber uint64) error
		CloseEpoch(ctx context.Context, tx pgx.Tx) error
		GetClosedEpochInfo(ctx context.Context, tx pgx.Tx, epochNumber uint64) (*EpochInfo, error)
		UpdateEpochDuration(ctx context.Context, tx pgx.Tx, durationMinutes int, epochID int) error
		InsertEpochStats(ctx context.Context, tx pgx.Tx, epochID int, durationMinutes int) error
		GetCurrentEpochValidators(ctx context.Context, tx pgx.Tx) ([]CurrentEpochValidator, error)
		InsertDowntimeEvent(ctx context.Context, tx pgx.Tx, validatorID int, epochID int, reason Reason, details string) error
		// GetEpochReport(ctx context.Context, tx pgx.Tx, epochNumber int) ([]EpochReport, error)
		// GetWeeklyReport(ctx context.Context, tx pgx.Tx, startEpoch int, endEpoch int) ([]WeeklyReport, error)
		// GetWeeklyReportDetails(ctx context.Context, tx pgx.Tx, startEpoch int, endEpoch int) ([]WeeklyReportDetails, error)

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

	EpochInfo struct {
		EpochID         int       `db:"epoch_id"`
		StartTime       time.Time `db:"start_time"`
		EndTime         time.Time `db:"end_time"`
		DurationMinutes int       `db:"duration_minutes"`
	}

	ValidatorIDMap struct {
		ID      int    `db:"id"`
		Address string `db:"address"`
	}

	CurrentEpochValidator struct {
		ValidatorID int       `db:"validator_id"`
		Address     string    `db:"address"`
		Name        string    `db:"name"`
		URL         string    `db:"url"`
		EpochID     int       `db:"epoch_id"`
		EpochNumber int       `db:"epoch_number"`
		StartTime   time.Time `db:"start_time"`
	}

	EpochReport struct {
		Address          string    `db:"address"`
		Name             string    `db:"name"`
		DurationMinutes  int       `db:"duration_minutes"`
		DowntimeMinutes  int       `db:"downtime_minutes"`
		UptimeMinutes    int       `db:"uptime_minutes"`
		UptimePercentage float64   `db:"uptime_percentage"`
		EpochNumber      int       `db:"epoch_number"`
		StartTime        time.Time `db:"start_time"`
		EndTime          time.Time `db:"end_time"`
	}

	WeeklyReport struct {
		Address                 string  `db:"address"`
		Name                    string  `db:"name"`
		EpochsElected           int     `db:"epochs_elected"`
		TotalDurationMinutes    int     `db:"total_duration_minutes"`
		TotalDowntimeMinutes    int     `db:"total_downtime_minutes"`
		TotalUptimeMinutes      int     `db:"total_uptime_minutes"`
		OverallUptimePercentage float64 `db:"overall_uptime_percentage"`
	}

	WeeklyReportDetails struct {
		Address       string `db:"address"`
		Name          string `db:"name"`
		ElectedEpochs string `db:"elected_epochs"`
		EpochsElected int    `db:"epochs_elected"`
		TotalDowntime int    `db:"total_downtime"`
	}
)

const (
	HTTP_ERROR_DOWN         Reason = "HTTP_ERROR_DOWN"
	NETWORK_ERROR_DOWN      Reason = "NETWORK_ERROR_DOWN"
	LARGE_DELTA_DOWN        Reason = "LARGE_DELTA_DOWN"
	INCORRECT_METADATA_DOWN Reason = "INCORRECT_METADATA_DOWN"
)
