package metadata

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/kamikazechaser/neptune/internal/chain"
	"github.com/kamikazechaser/neptune/internal/util"
)

func TestE2EMetadataClient(t *testing.T) {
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
	logger.Info("Starting e2e tests for metadata client",
		"chain_id", chainID,
		"rpc_endpoint", rpcEndpoint,
	)

	chainProvider := chain.NewChainProvider(chain.ChainOpts{
		ChainID:     chainID,
		RPCEndpoint: rpcEndpoint,
		Logg:        logger,
	})

	metadataClient := NewMetadataClient(MetadataOpts{
		Logg: logger,
	})

	logger.Info("Metadata client created successfully")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	t.Run("FetchMetadata", func(t *testing.T) {
		testFetchMetadata(t, ctx, chainProvider, metadataClient, logger)
	})

	logger.Info("All metadata e2e tests completed")
}

func testFetchMetadata(t *testing.T, ctx context.Context, chainProvider *chain.Chain, metadataClient *MetadataClient, logger *slog.Logger) {
	logger.Info("Testing FetchMetadata")

	logger.Info("Fetching elected accounts from chain")
	accounts, err := chainProvider.GetElectedAccounts(ctx)
	if err != nil {
		t.Fatalf("Failed to get elected accounts: %v", err)
		return
	}

	logger.Info("Elected accounts retrieved",
		"count", len(accounts),
	)

	if len(accounts) == 0 {
		t.Skip("No elected accounts available for metadata test")
		return
	}

	names, err := chainProvider.GetNamesBatched(ctx, accounts)
	if err != nil {
		t.Fatalf("Failed to get names: %v", err)
		return
	}

	testAccounts := accounts

	logger.Info("Fetching metadata URLs from chain",
		"account_count", len(testAccounts),
	)

	metadataURLs, err := chainProvider.GetMetadataURLsBatched(ctx, testAccounts)
	if err != nil {
		t.Fatalf("Failed to get metadata URLs: %v", err)
		return
	}

	logger.Info("Metadata URLs retrieved",
		"url_count", len(metadataURLs),
	)

	for i, url := range metadataURLs {
		logger.Info("Metadata URL",
			"index", i,
			"address", testAccounts[i].Hex(),
			"url", url,
		)
		t.Logf("URL %d (%s): %s", i, testAccounts[i].Hex(), url)
	}

	validURLs := make([]string, 0)
	for _, url := range metadataURLs {
		if url != "" {
			validURLs = append(validURLs, url)
		}
	}

	if len(validURLs) == 0 {
		t.Skip("No valid metadata URLs available for testing")
		return
	}

	logger.Info("Valid metadata URLs for fetching",
		"count", len(validURLs),
	)

	logger.Info("Fetching metadata from URLs",
		"url_count", len(validURLs),
	)

	results := metadataClient.FetchMetadata(ctx, validURLs)

	logger.Info("Metadata fetch completed",
		"result_count", len(results),
	)

	successCount := 0
	errorCount := 0

	for i, result := range results {
		if result.Error != nil {
			errorCount++
			logger.Error("Failed to fetch metadata",
				"index", i,
				"url", result.URL,
				"error", result.Error,
			)
			t.Logf("Error %d - URL: %s, Error: %v", i, result.URL, result.Error)
		} else {

			for _, claim := range result.Metadata.Claims {
				if claim.RPCURL == "" {
					continue
				}
				if names[i] == "" {
					names[i] = result.Metadata.Meta.Address
				}
				successCount++
				logger.Info("Claim details",
					"address", result.Metadata.Meta.Address,
					"name", names[i],
					"rpc_url", claim.RPCURL,
				)
			}
		}
	}

	logger.Info("Metadata fetch summary",
		"total", len(results),
		"success", successCount,
		"errors", errorCount,
	)

	if successCount == 0 {
		t.Error("No metadata was successfully fetched")
	}
}
