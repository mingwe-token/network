package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNodecheckReadOnlySmoke(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/health":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","result":{}}`))
		case "/status":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","result":{"node_info":{"network":"mingwe-dev-1","version":"test"},"sync_info":{"latest_block_height":"12","catching_up":false}}}`))
		case "/net_info":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","result":{"n_peers":"2"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	if err := run(context.Background(), srv.URL, "mingwe-dev-1", 1, true); err != nil {
		t.Fatal(err)
	}
}
func TestNodecheckRejectsWrongChain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var result any
		switch r.URL.Path {
		case "/health":
			result = map[string]any{"result": map[string]any{}}
		case "/status":
			result = map[string]any{"result": map[string]any{"node_info": map[string]any{"network": "wrong"}, "sync_info": map[string]any{"latest_block_height": "1", "catching_up": false}}}
		case "/net_info":
			result = map[string]any{"result": map[string]any{"n_peers": "0"}}
		}
		_ = json.NewEncoder(w).Encode(result)
	}))
	defer srv.Close()
	if err := run(context.Background(), srv.URL, "mingwe-dev-1", 0, false); err == nil {
		t.Fatal("expected chain mismatch")
	}
}
