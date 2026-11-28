// mingwe-nodecheck performs a read-only smoke check against a CometBFT RPC.
// It does not submit transactions, modify genesis, or touch node databases.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type envelope struct {
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}
type statusResult struct {
	NodeInfo struct {
		Network string `json:"network"`
		Version string `json:"version"`
	} `json:"node_info"`
	SyncInfo struct {
		LatestBlockHeight string `json:"latest_block_height"`
		CatchingUp        bool   `json:"catching_up"`
	} `json:"sync_info"`
}
type netInfoResult struct {
	NPeers string `json:"n_peers"`
}

type rpcClient struct {
	base string
	http *http.Client
}

func (c rpcClient) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("RPC %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("RPC %s returned %s", path, resp.Status)
	}
	var e envelope
	if err := json.NewDecoder(resp.Body).Decode(&e); err != nil {
		return fmt.Errorf("decode RPC %s: %w", path, err)
	}
	if len(e.Error) > 0 && string(e.Error) != "null" {
		return fmt.Errorf("RPC %s error: %s", path, e.Error)
	}
	if err := json.Unmarshal(e.Result, out); err != nil {
		return fmt.Errorf("decode RPC result %s: %w", path, err)
	}
	return nil
}
func run(ctx context.Context, rpc, expectedChain string, minPeers int, requireSynced bool) error {
	c := rpcClient{base: strings.TrimRight(rpc, "/"), http: &http.Client{Timeout: 5 * time.Second}}
	var health map[string]any
	if err := c.get(ctx, "/health", &health); err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	var s statusResult
	if err := c.get(ctx, "/status", &s); err != nil {
		return fmt.Errorf("status check failed: %w", err)
	}
	var n netInfoResult
	if err := c.get(ctx, "/net_info", &n); err != nil {
		return fmt.Errorf("peer check failed: %w", err)
	}
	var peers int
	if _, err := fmt.Sscanf(n.NPeers, "%d", &peers); err != nil {
		return fmt.Errorf("invalid n_peers value %q", n.NPeers)
	}
	if expectedChain != "" && s.NodeInfo.Network != expectedChain {
		return fmt.Errorf("chain ID mismatch: RPC=%q expected=%q", s.NodeInfo.Network, expectedChain)
	}
	if requireSynced && s.SyncInfo.CatchingUp {
		return errors.New("node reports catching_up=true")
	}
	if peers < minPeers {
		return fmt.Errorf("peer count %d is below required minimum %d", peers, minPeers)
	}
	fmt.Printf("MINGWE node RPC check OK\nChain ID: %s\nCometBFT: %s\nLatest height: %s\nCatching up: %t\nPeers: %d\n", s.NodeInfo.Network, s.NodeInfo.Version, s.SyncInfo.LatestBlockHeight, s.SyncInfo.CatchingUp, peers)
	return nil
}
func main() {
	rpc := flag.String("rpc", "http://127.0.0.1:26657", "CometBFT RPC base URL (use localhost/private tunnel by default)")
	chain := flag.String("chain-id", "mingwe-dev-1", "expected CometBFT chain ID; empty disables chain check")
	peers := flag.Int("min-peers", 0, "minimum connected peers required (0 for single-node smoke test)")
	synced := flag.Bool("require-synced", false, "fail if node is catching up")
	timeout := flag.Duration("timeout", 15*time.Second, "overall check timeout")
	flag.Parse()
	if *peers < 0 {
		fmt.Fprintln(os.Stderr, "-min-peers cannot be negative")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	if err := run(ctx, *rpc, *chain, *peers, *synced); err != nil {
		fmt.Fprintln(os.Stderr, "NODE CHECK FAILED:", err)
		os.Exit(1)
	}
}
