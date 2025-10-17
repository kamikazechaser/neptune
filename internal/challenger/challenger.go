package challenger

import (
	"context"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/kamikazechaser/neptune/internal/chain"
	"github.com/kamikazechaser/neptune/internal/forno"
	"github.com/kamikazechaser/neptune/internal/store"
	"github.com/sourcegraph/conc/pool"
)

const checkInterval = 1 * time.Minute

type ChallengerOpts struct {
	Store           store.Store
	Chain           *chain.RPCClient
	Logg            *slog.Logger
	Forno           *forno.Forno
	AcceptableDelta int64
}

type Challenger struct {
	acceptableDelta int64
	store           store.Store
	chain           *chain.RPCClient
	forno           *forno.Forno
	logg            *slog.Logger
	stopCh          chan struct{}
	ticker          *time.Ticker
	mu              sync.Mutex
	isRunning       bool
}

func NewChallenger(o ChallengerOpts) *Challenger {
	return &Challenger{
		acceptableDelta: o.AcceptableDelta,
		store:           o.Store,
		chain:           o.Chain,
		forno:           o.Forno,
		logg:            o.Logg,
		stopCh:          make(chan struct{}),
		ticker:          time.NewTicker(checkInterval),
	}
}

func (c *Challenger) RunRound(ctx context.Context) error {
	c.mu.Lock()
	if c.isRunning {
		c.logg.Warn("skipping challenger round, previous round still in progress")
		c.mu.Unlock()
		return nil
	}
	c.isRunning = true
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		c.isRunning = false
		c.logg.Info("challenger round completed")
		c.mu.Unlock()
	}()

	tx, err := c.store.BeginTx(ctx)
	if err != nil {
		c.logg.Error("failed to begin transaction for bootstrap", "error", err)
		return err
	}
	defer tx.Rollback(ctx)

	validators, err := c.store.GetCurrentEpochValidators(ctx, tx)
	if err != nil {
		c.logg.Error("failed to get current epoch validators", "error", err)
		return err
	}
	c.logg.Info("started challenge round", "count", len(validators))

	currentEpoch, err := c.store.GetCurrentEpoch(ctx, tx)
	if err != nil {
		c.logg.Error("failed to get current epoch", "error", err)
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		c.logg.Error("failed to commit transaction", "error", err)
		return err
	}

	p := pool.New().WithMaxGoroutines(110).WithErrors()
	for _, validator := range validators {
		p.Go(func() error {
			return c.Challenge(ctx, validator, currentEpoch.EpochID)
		})
	}

	if err := p.Wait(); err != nil {
		return err
	}

	return nil
}

func (c *Challenger) Challenge(ctx context.Context, validator store.CurrentEpochValidator, epochID int) error {
	tx, err := c.store.BeginTx(ctx)
	if err != nil {
		c.logg.Error("failed to begin transaction for bootstrap", "error", err)
		return err
	}
	defer tx.Rollback(ctx)

	if validator.URL == "" {
		if insertErr := c.store.InsertDowntimeEvent(ctx, tx, validator.ValidatorID, epochID, store.INCORRECT_METADATA_DOWN, ""); insertErr != nil {
			c.logg.Error("failed to insert downtime event for server error", "server", validator.Address, "error", insertErr)
		}
		c.logg.Debug("challenged validator with empty URL", "address", validator.Address)
		return tx.Commit(ctx)
	}

	validatorBlock, err := c.chain.GetBlockNumber(ctx, validator.URL)
	if err != nil {
		if chain.IsHTTPError(err) && chain.HTTPStatusCode(err) > 400 {
			if insertErr := c.store.InsertDowntimeEvent(ctx, tx, validator.ValidatorID, epochID, store.HTTP_ERROR_DOWN, err.Error()); insertErr != nil {
				c.logg.Error("failed to insert downtime event for server error", "server", validator.Address, "error", insertErr)
			}
			c.logg.Debug("server error", "url", validator.URL, "error", err, "err_type", store.HTTP_ERROR_DOWN)
		} else {
			if insertErr := c.store.InsertDowntimeEvent(ctx, tx, validator.ValidatorID, epochID, store.NETWORK_ERROR_DOWN, err.Error()); insertErr != nil {
				c.logg.Error("failed to insert downtime event for network error", "server", validator.Address, "error", insertErr)
			}
			c.logg.Debug("network error", "url", validator.URL, "error", err, "err_type", store.NETWORK_ERROR_DOWN)
		}
		return tx.Commit(ctx)
	}

	fornoHead := int64(c.forno.GetHead())
	validatorHead := int64(validatorBlock)
	blockDelta := fornoHead - validatorHead

	if blockDelta > c.acceptableDelta {
		if err := c.store.InsertDowntimeEvent(ctx, tx, validator.ValidatorID, epochID, store.LARGE_DELTA_DOWN, strconv.FormatInt(blockDelta, 10)); err != nil {
			c.logg.Error("failed to insert downtime event for critical delta", "server", validator.Address, "error", err)
		}
		c.logg.Debug("critical block delta detected",
			"err_type", store.LARGE_DELTA_DOWN,
			"server", validator.URL,
			"forno_block", fornoHead,
			"validator_block", validatorHead,
			"block_delta", blockDelta)
	}
	return tx.Commit(ctx)
}

func (c *Challenger) Start() {
	for {
		select {
		case <-c.stopCh:
			c.logg.Debug("challenger shutting down")
			return
		case <-c.ticker.C:
			c.logg.Debug("starting challenger round")
			if err := c.RunRound(context.Background()); err != nil {
				c.logg.Error("challenger round failed", "error", err)
			} else {
				c.logg.Debug("challenger round completed successfully")
			}
		}
	}

}

func (c *Challenger) Stop() {
	c.ticker.Stop()
	c.stopCh <- struct{}{}
}
