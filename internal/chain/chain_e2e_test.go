package chain

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/kamikazechaser/neptune/internal/util"
)

func TestE2EChainProvider(t *testing.T) {
	chainIDStr := os.Getenv("CHAIN_ID")
	rpcEndpoint := os.Getenv("ETH_RPC_URL")

	if chainIDStr == "" || rpcEndpoint == "" {
		t.Skip("Skipping e2e test: CHAIN_ID and ETH_RPC_URL environment variables must be set")
	}

	chainID, err := strconv.ParseInt(chainIDStr, 10, 64)
	if err != nil {
		t.Fatalf("Failed to parse CHAIN_ID: %v", err)
	}

	logger := util.InitLogger()
	logger.Info("Starting e2e tests for chain provider",
		"chain_id", chainID,
		"rpc_endpoint", rpcEndpoint,
	)

	chainProvider := NewChainProvider(ChainOpts{
		ChainID:     chainID,
		RPCEndpoint: rpcEndpoint,
		Logg:        logger,
	})

	if chainProvider == nil {
		t.Fatal("Failed to create chain provider")
	}

	logger.Info("Chain provider created successfully",
		"rpc_endpoint", chainProvider.rpcEndpoint,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	t.Run("GetCurrentEpoch", func(t *testing.T) {
		testGetCurrentEpoch(t, ctx, chainProvider, logger)
	})

	t.Run("GetElectedAccounts", func(t *testing.T) {
		testGetElectedAccounts(t, ctx, chainProvider, logger)
	})

	t.Run("GetMetadataURLsBatched", func(t *testing.T) {
		testGetMetadataURLsBatched(t, ctx, chainProvider, logger)
	})

	t.Run("GetNamesBatched", func(t *testing.T) {
		testGetNamesBatched(t, ctx, chainProvider, logger)
	})

	logger.Info("All e2e tests completed")
}

func testGetCurrentEpoch(t *testing.T, ctx context.Context, chainProvider *Chain, logger *slog.Logger) {
	logger.Info("Testing GetCurrentEpoch")

	epoch, err := chainProvider.GetCurrentEpoch(ctx)
	if err != nil {
		t.Errorf("GetCurrentEpoch failed: %v", err)
		logger.Error("GetCurrentEpoch failed", "error", err)
		return
	}

	logger.Info("GetCurrentEpoch result",
		"epoch", epoch,
	)

	if epoch == 0 {
		t.Error("GetCurrentEpoch returned epoch 0, which might be unexpected")
	}

	t.Logf("Current epoch: %d", epoch)
}

func testGetElectedAccounts(t *testing.T, ctx context.Context, chainProvider *Chain, logger *slog.Logger) {
	logger.Info("Testing GetElectedAccounts")

	accounts, err := chainProvider.GetElectedAccounts(ctx)
	if err != nil {
		t.Errorf("GetElectedAccounts failed: %v", err)
		logger.Error("GetElectedAccounts failed", "error", err)
		return
	}

	logger.Info("GetElectedAccounts result",
		"count", len(accounts),
	)

	for i, account := range accounts {
		logger.Info("Elected account",
			"index", i,
			"address", account.Hex(),
		)
		t.Logf("Account %d: %s", i, account.Hex())
	}

	if len(accounts) == 0 {
		t.Log("Warning: No elected accounts found")
	}
}

func testGetMetadataURLsBatched(t *testing.T, ctx context.Context, chainProvider *Chain, logger *slog.Logger) {
	logger.Info("Testing GetMetadataURLsBatched")

	accounts, err := chainProvider.GetElectedAccounts(ctx)
	if err != nil {
		t.Skipf("Skipping GetMetadataURLsBatched test: failed to get elected accounts: %v", err)
		return
	}

	if len(accounts) == 0 {
		t.Skip("Skipping GetMetadataURLsBatched test: no elected accounts available")
		return
	}

	testAccounts := accounts
	logger.Info("Testing GetMetadataURLsBatched",
		"account_count", len(testAccounts),
	)

	urls, err := chainProvider.GetMetadataURLsBatched(ctx, testAccounts)
	if err != nil {
		t.Errorf("GetMetadataURLsBatched failed: %v", err)
		logger.Error("GetMetadataURLsBatched failed", "error", err)
		return
	}

	logger.Info("GetMetadataURLsBatched result",
		"url_count", len(urls),
	)

	if len(urls) != len(testAccounts) {
		t.Errorf("Expected %d URLs, got %d", len(testAccounts), len(urls))
	}

	for i, url := range urls {
		logger.Info("Metadata URL from batch",
			"index", i,
			"address", testAccounts[i].Hex(),
			"url", url,
		)
		t.Logf("URL %d (%s): %s", i, testAccounts[i].Hex(), url)
	}
}

func testGetNamesBatched(t *testing.T, ctx context.Context, chainProvider *Chain, logger *slog.Logger) {
	logger.Info("Testing GetNamesBatched")

	accounts, err := chainProvider.GetElectedAccounts(ctx)
	if err != nil {
		t.Skipf("Skipping GetNamesBatched test: failed to get elected accounts: %v", err)
		return
	}

	if len(accounts) == 0 {
		t.Skip("Skipping GetNamesBatched test: no elected accounts available")
		return
	}

	testAccounts := accounts
	logger.Info("Testing GetNamesBatched",
		"account_count", len(testAccounts),
	)

	names, err := chainProvider.GetNamesBatched(ctx, testAccounts)
	if err != nil {
		t.Errorf("GetNamesBatched failed: %v", err)
		logger.Error("GetNamesBatched failed", "error", err)
		return
	}

	logger.Info("GetNamesBatched result",
		"name_count", len(names),
	)

	if len(names) != len(testAccounts) {
		t.Errorf("Expected %d names, got %d", len(testAccounts), len(names))
	}

	for i, name := range names {
		logger.Info("Name from batch",
			"index", i,
			"address", testAccounts[i].Hex(),
			"name", name,
		)
		t.Logf("Name %d (%s): %s", i, testAccounts[i].Hex(), name)
	}
}
