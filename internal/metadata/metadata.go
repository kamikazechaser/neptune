package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/sourcegraph/conc/pool"
)

type (
	MetadataOpts struct {
		Logg *slog.Logger
	}

	MetadataClient struct {
		logg       *slog.Logger
		httpClient *http.Client
	}

	ClaimResponse struct {
		Claims []struct {
			RPCURL    string `json:"rpcUrl"`
			Timestamp int    `json:"timestamp"`
			Type      string `json:"type"`
		} `json:"claims"`
		Meta struct {
			Address   string `json:"address"`
			Signature string `json:"signature"`
		} `json:"meta"`
	}

	MetadataResult struct {
		URL      string
		Metadata *ClaimResponse
		Error    error
	}
)

func NewMetadataClient(o MetadataOpts) *MetadataClient {
	return &MetadataClient{
		logg: o.Logg,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *MetadataClient) FetchMetadata(ctx context.Context, urls []string) []MetadataResult {
	p := pool.New().WithMaxGoroutines(110)
	results := make([]MetadataResult, len(urls))

	for i, url := range urls {
		i, url := i, url
		p.Go(func() {
			metadata, err := c.fetchSingleMetadata(ctx, url)
			results[i] = MetadataResult{
				URL:      url,
				Metadata: metadata,
				Error:    err,
			}
		})
	}

	p.Wait()
	return results
}

func (c *MetadataClient) fetchSingleMetadata(ctx context.Context, url string) (*ClaimResponse, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d for URL %s", resp.StatusCode, url)
	}

	var metadata ClaimResponse
	if err := json.NewDecoder(resp.Body).Decode(&metadata); err != nil {
		return nil, fmt.Errorf("failed to decode JSON from %s: %w", url, err)
	}

	return &metadata, nil
}
