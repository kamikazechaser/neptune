package forno

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/event"
)

type (
	FornoOpts struct {
		Logg              *slog.Logger
		WebsocketEndpoint string
	}

	Forno struct {
		head        atomic.Uint64
		stopCh      chan struct{}
		realtimeSub ethereum.Subscription
		ethClient   *ethclient.Client
		logg        *slog.Logger
	}

	CallbackFn func(uint64)
)

const resubscribeInterval = 2 * time.Second

func New(o FornoOpts) (*Forno, error) {
	ethClient, err := ethclient.Dial(o.WebsocketEndpoint)
	if err != nil {
		return nil, err
	}

	return &Forno{
		logg:      o.Logg,
		stopCh:    make(chan struct{}),
		ethClient: ethClient,
	}, nil
}

func (f *Forno) UpdateHead(head uint64) {
	f.head.Store(head)
}

func (f *Forno) GetHead() uint64 {
	return f.head.Load()
}

func (f *Forno) Stop() {
	if f.realtimeSub != nil {
		f.realtimeSub.Unsubscribe()
	}
}

func (f *Forno) Start() {
	f.realtimeSub = event.ResubscribeErr(resubscribeInterval, f.resubscribeFn())
}

func (f *Forno) receiveRealtimeBlocks(ctx context.Context, fn CallbackFn) (ethereum.Subscription, error) {
	newHeadersReceiver := make(chan *types.Header, 1)
	sub, err := f.ethClient.SubscribeNewHead(ctx, newHeadersReceiver)
	f.logg.Info("realtime syncer connected to ws endpoint")
	if err != nil {
		return nil, err
	}

	return event.NewSubscription(func(quit <-chan struct{}) error {
		eventsCtx, eventsCancel := context.WithCancel(context.Background())
		defer eventsCancel()

		go func() {
			select {
			case <-quit:
				f.logg.Info("realtime syncer stopping")
				eventsCancel()
			case <-eventsCtx.Done():
				return
			}
		}()

		for {
			select {
			case header := <-newHeadersReceiver:
				fn(header.Number.Uint64())
				f.logg.Debug("new block received from forno", "blockNumber", header.Number.Uint64())
			case <-eventsCtx.Done():
				f.logg.Info("realtime syncer shutting down")
				return nil
			case err := <-sub.Err():
				return err
			}
		}
	}), nil
}

func (f *Forno) resubscribeFn() event.ResubscribeErrFunc {
	return func(ctx context.Context, err error) (event.Subscription, error) {
		if err != nil {
			f.logg.Warn("resubscribing after failed subscription", "error", err)
		}
		return f.receiveRealtimeBlocks(ctx, f.UpdateHead)
	}
}
