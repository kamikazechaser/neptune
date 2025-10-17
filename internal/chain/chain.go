package chain

import (
	"context"
	"log/slog"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/grassrootseconomics/ethutils"
	"github.com/lmittmann/w3"
	"github.com/lmittmann/w3/module/eth"
	"github.com/lmittmann/w3/w3types"
)

type (
	ChainOpts struct {
		ChainID     int64
		RPCEndpoint string
		Logg        *slog.Logger
	}

	Chain struct {
		logg        *slog.Logger
		chain       *ethutils.Provider
		rpcEndpoint string
	}
)

var (
	scoreManagerProxy = w3.A("0xF424B5e85B290b66aC20f8A9EAB75E25a526725E")
	accountsProxy     = w3.A("0x7d21685C17607338b313a7174bAb6620baD0aaB7")

	getElectedAccountsGetter = w3.MustNewFunc("getElectedAccounts()", "address[]")
	getMetadataURL           = w3.MustNewFunc("getMetadataURL(address)", "string")
	getCurrentEpoch          = w3.MustNewFunc("getCurrentEpochNumber()", "uint256")
	getName                  = w3.MustNewFunc("getName(address)", "string")
)

func NewChainProvider(o ChainOpts) *Chain {
	return &Chain{
		logg:        o.Logg,
		chain:       ethutils.NewProvider(o.RPCEndpoint, o.ChainID),
		rpcEndpoint: o.RPCEndpoint,
	}
}

func (c *Chain) GetElectedAccounts(ctx context.Context) ([]common.Address, error) {
	var electedAccounts []common.Address

	if err := c.chain.Client.CallCtx(
		ctx,
		eth.CallFunc(scoreManagerProxy, getElectedAccountsGetter).Returns(&electedAccounts),
	); err != nil {
		return nil, err
	}

	return electedAccounts, nil
}

func (c *Chain) GetCurrentEpoch(ctx context.Context) (uint64, error) {
	var currentEpochNumber *big.Int
	if err := c.chain.Client.CallCtx(
		ctx,
		eth.CallFunc(scoreManagerProxy, getCurrentEpoch).Returns(&currentEpochNumber),
	); err != nil {
		return 0, err
	}
	return currentEpochNumber.Uint64(), nil
}

func (c *Chain) GetMetadataURLsBatched(ctx context.Context, addrs []common.Address) ([]string, error) {
	addrsCount := len(addrs)
	calls := make([]w3types.RPCCaller, addrsCount)
	metadataURLs := make([]string, addrsCount)

	for i, v := range addrs {
		calls[i] = eth.CallFunc(accountsProxy, getMetadataURL, v).Returns(&metadataURLs[i])
	}

	if err := c.chain.Client.CallCtx(ctx, calls...); err != nil {
		return nil, err
	}

	return metadataURLs, nil
}

func (c *Chain) GetNamesBatched(ctx context.Context, addrs []common.Address) ([]string, error) {
	addrsCount := len(addrs)
	calls := make([]w3types.RPCCaller, addrsCount)
	names := make([]string, addrsCount)

	for i, v := range addrs {
		calls[i] = eth.CallFunc(accountsProxy, getName, v).Returns(&names[i])
	}

	if err := c.chain.Client.CallCtx(ctx, calls...); err != nil {
		return nil, err
	}

	return names, nil
}
