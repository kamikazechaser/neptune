package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/kamikazechaser/neptune/internal/api"
	"github.com/kamikazechaser/neptune/internal/chain"
	"github.com/kamikazechaser/neptune/internal/challenger"
	"github.com/kamikazechaser/neptune/internal/forno"
	"github.com/kamikazechaser/neptune/internal/metadata"
	"github.com/kamikazechaser/neptune/internal/store"
	"github.com/kamikazechaser/neptune/internal/updater"
	"github.com/kamikazechaser/neptune/internal/util"
	"github.com/knadh/goyesql/v2"
	"github.com/knadh/koanf/v2"
)

const defaultGracefulShutdownPeriod = time.Second * 20

var (
	build = "dev"

	confFlag             string
	migrationsFolderFlag string
	queriesFlag          string

	lo *slog.Logger
	ko *koanf.Koanf
)

func init() {
	flag.StringVar(&confFlag, "config", "config.toml", "Config file location")
	flag.StringVar(&migrationsFolderFlag, "migrations", "migrations/", "Migrations folder location")
	flag.StringVar(&queriesFlag, "queries", "queries.sql", "Queries file location")
	flag.Parse()

	lo = util.InitLogger()
	ko = util.InitConfig(lo, confFlag)

	lo.Info("starting neptune service", "build", build)
}

func main() {
	var wg sync.WaitGroup
	ctx, stop := notifyShutdown()

	pgQueries, err := loadQueries(queriesFlag)
	if err != nil {
		lo.Error("could not load queries", "error", err)
		os.Exit(1)
	}
	lo.Debug("queries loaded successfully")

	chainProvider := chain.NewChainProvider(chain.ChainOpts{
		ChainID:     ko.MustInt64("chain.id"),
		RPCEndpoint: ko.MustString("chain.rpc_endpoint"),
		Logg:        lo,
	})

	rpcHTTPClient := chain.NewRPCClient(chain.RPCClientOpts{
		Logg: lo,
	})

	pgStore, err := store.NewPgStore(store.PgOpts{
		Logg:                 lo,
		DSN:                  ko.MustString("postgres.dsn"),
		MigrationsFolderPath: migrationsFolderFlag,
		Queries:              pgQueries,
	})
	if err != nil {
		lo.Error("could not initialize postgres store", "error", err)
		os.Exit(1)
	}
	lo.Debug("postgres store initialized successfully")

	fornoClient, err := forno.New(forno.FornoOpts{
		Logg:              lo,
		WebsocketEndpoint: ko.MustString("chain.forno_websocket"),
	})
	if err != nil {
		lo.Error("could not initialize forno client", "error", err)
		os.Exit(1)
	}
	lo.Debug("forno client initialized")

	ch := challenger.NewChallenger(challenger.ChallengerOpts{
		Store:           pgStore,
		Chain:           rpcHTTPClient,
		Forno:           fornoClient,
		Logg:            lo,
		AcceptableDelta: ko.MustInt64("challenger.acceptable_delta"),
	})
	lo.Debug("challenger initialized")

	metadataClient := metadata.NewMetadataClient(metadata.MetadataOpts{
		Logg: lo,
	})
	lo.Debug("metadata client initialized")

	up := updater.NewUpdater(updater.UpdaterOpts{
		Store:          pgStore,
		Chain:          chainProvider,
		MetadataClient: metadataClient,
		Logg:           lo,
	})
	lo.Debug("updater initialized")

	if err := up.Bootstrap(ctx); err != nil {
		lo.Error("updater collect and store RPC failed", "error", err)
		os.Exit(1)
	}
	// Start fallback loop for updater
	wg.Add(1)
	go func() {
		defer wg.Done()
		lo.Info("starting updater fallback loop")
		up.StartFallbackLoop(ctx)
	}()

	apiServer := api.New(api.APIOpts{
		CallbackSecret: ko.MustString("api.callback_secret"),
		EnableMetrics:  ko.Bool("metrics.enable"),
		ListenAddress:  ko.MustString("api.address"),
		Logg:           lo,
		Store:          pgStore,
		Updater:        up,
	})

	wg.Add(1)
	go func() {
		defer wg.Done()
		lo.Info("metrics and stats server starting", "address", ko.MustString("api.address"))
		if err := apiServer.Start(); err != http.ErrServerClosed && err != nil {
			lo.Error("failed to start API server", "error", err)
			os.Exit(1)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := ch.RunRound(ctx); err != nil {
			lo.Error("challenger run failed", "error", err)
			os.Exit(1)
		}
		ch.Start()
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		lo.Info("starting forno client")
		fornoClient.Start()
	}()

	<-ctx.Done()
	lo.Info("shutdown signal received")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), defaultGracefulShutdownPeriod)

	wg.Add(1)
	go func() {
		defer wg.Done()
		ch.Stop()
		fornoClient.Stop()
		apiServer.Stop(shutdownCtx)
	}()

	go func() {
		wg.Wait()
		stop()
		cancel()
		os.Exit(0)
	}()

	<-shutdownCtx.Done()
	if errors.Is(shutdownCtx.Err(), context.DeadlineExceeded) {
		stop()
		cancel()
		lo.Error("graceful shutdown period exceeded, forcefully shutting down")
	}
	os.Exit(1)
}

func notifyShutdown() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
}

func loadQueries(queriesPath string) (*store.PgQueries, error) {
	parsedQueries, err := goyesql.ParseFile(queriesPath)
	if err != nil {
		return nil, err
	}

	loadedQueries := &store.PgQueries{}

	if err := goyesql.ScanToStruct(loadedQueries, parsedQueries, nil); err != nil {
		return nil, fmt.Errorf("failed to scan queries %v", err)
	}

	return loadedQueries, nil
}
