package chain

import (
	"context"
	"log/slog"
	"os"
	"testing"
)

func TestGetBlockByNumber(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	client := NewRPCClient(RPCClientOpts{Logg: logger})

	t.Run("latest", func(t *testing.T) {
		block, err := client.GetBlockNumber(context.Background(), "https://forno.celo.org")
		if err != nil {
			t.Fatalf("GetBlockByNumber failed: %v", err)
		}

		logger.Info("Received block", "number", block)
	})
}
