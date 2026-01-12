package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type RPCRequest struct {
	Jsonrpc string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      int           `json:"id"`
}

type RPCResponse struct {
	Result interface{} `json:"result"`
	Error  interface{} `json:"error"`
}

func callRPC(url, method string) (time.Duration, error) {
	reqBody := RPCRequest{
		Jsonrpc: "2.0",
		Method:  method,
		Params:  []interface{}{},
		ID:      1,
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal request: %w", err)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	start := time.Now()

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return 0, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	latency := time.Since(start)

	if resp.StatusCode != http.StatusOK {
		return latency, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return latency, fmt.Errorf("failed to read response: %w", err)
	}

	var rpcResp RPCResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return latency, fmt.Errorf("failed to parse response: %w", err)
	}

	if rpcResp.Error != nil {
		return latency, fmt.Errorf("RPC error: %v", rpcResp.Error)
	}

	if rpcResp.Result == nil {
		return latency, fmt.Errorf("no result in response")
	}

	return latency, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: rpc-health <RPC_URL> [METHOD]")
		fmt.Println("  RPC_URL: The RPC endpoint URL (e.g., http://localhost:8545)")
		fmt.Println("  METHOD:  Optional JSON-RPC method (default: eth_blockNumber)")
		os.Exit(1)
	}

	rpcURL := os.Args[1]
	method := "eth_blockNumber"
	if len(os.Args) >= 3 {
		method = os.Args[2]
	}

	latency, err := callRPC(rpcURL, method)
	if err != nil {
		fmt.Fprintf(os.Stderr, "RPC Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("RPC OK | %s latency: %s\n", method, latency)
}
