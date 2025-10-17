package chain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type (
	RPCClientOpts struct {
		Logg *slog.Logger
	}

	RPCClient struct {
		logg       *slog.Logger
		httpClient *http.Client
	}

	RPCRequest struct {
		JSONRPC string        `json:"jsonrpc"`
		Method  string        `json:"method"`
		Params  []interface{} `json:"params"`
		ID      int           `json:"id"`
	}

	RPCResponse struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      int             `json:"id"`
		Result  json.RawMessage `json:"result,omitempty"`
		Error   *RPCError       `json:"error,omitempty"`
	}

	RPCError struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	HTTPError struct {
		StatusCode int
		Message    string
	}

	Block struct {
		Hash                  string        `json:"hash"`
		ParentHash            string        `json:"parentHash"`
		Sha3Uncles            string        `json:"sha3Uncles"`
		Miner                 string        `json:"miner"`
		StateRoot             string        `json:"stateRoot"`
		TransactionsRoot      string        `json:"transactionsRoot"`
		ReceiptsRoot          string        `json:"receiptsRoot"`
		LogsBloom             string        `json:"logsBloom"`
		Difficulty            string        `json:"difficulty"`
		Number                string        `json:"number"`
		GasLimit              string        `json:"gasLimit"`
		GasUsed               string        `json:"gasUsed"`
		Timestamp             string        `json:"timestamp"`
		ExtraData             string        `json:"extraData"`
		MixHash               string        `json:"mixHash"`
		Nonce                 string        `json:"nonce"`
		BaseFeePerGas         string        `json:"baseFeePerGas"`
		WithdrawalsRoot       string        `json:"withdrawalsRoot"`
		BlobGasUsed           string        `json:"blobGasUsed"`
		ExcessBlobGas         string        `json:"excessBlobGas"`
		ParentBeaconBlockRoot string        `json:"parentBeaconBlockRoot"`
		Uncles                []any         `json:"uncles"`
		Transactions          []interface{} `json:"transactions"`
		Size                  string        `json:"size"`
		Withdrawals           []any         `json:"withdrawals"`
	}
)

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

func IsHTTPError(err error) bool {
	_, ok := err.(*HTTPError)
	return ok
}

func HTTPStatusCode(err error) int {
	if httpErr, ok := err.(*HTTPError); ok {
		return httpErr.StatusCode
	}
	return 0
}

const (
	MethodBlockNumber = "eth_blockNumber"
)

func NewRPCClient(o RPCClientOpts) *RPCClient {
	return &RPCClient{
		logg: o.Logg,
		httpClient: &http.Client{
			Transport: failsafeHTTPTransport(),
			Timeout:   10 * time.Second,
		},
	}
}

func (c *RPCClient) GetBlockNumber(ctx context.Context, rpcURL string) (uint64, error) {
	reqBody := RPCRequest{
		JSONRPC: "2.0",
		Method:  MethodBlockNumber,
		Params:  []interface{}{},
		ID:      1,
	}

	var result string
	if err := c.callRPC(ctx, rpcURL, reqBody, &result); err != nil {
		return 0, err
	}

	blockNum, err := strconv.ParseUint(result[2:], 16, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse block number: %w", err)
	}

	return blockNum, nil
}

func (c *RPCClient) callRPC(ctx context.Context, rpcURL string, reqBody RPCRequest, result interface{}) error {
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", rpcURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &HTTPError{StatusCode: resp.StatusCode, Message: "non-200 status code"}
	}

	var rpcResp RPCResponse
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		return fmt.Errorf("failed to decode JSON response: %w", err)
	}

	if rpcResp.Error != nil {
		return fmt.Errorf("RPC error: %d - %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	if err := json.Unmarshal(rpcResp.Result, result); err != nil {
		return fmt.Errorf("failed to unmarshal result: %w", err)
	}

	return nil
}
