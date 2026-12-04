package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"github.com/mingwe-chain/mingwe/internal/chain"
	"github.com/mingwe-chain/mingwe/internal/node"
	"github.com/mingwe-chain/mingwe/internal/state"
	"github.com/mingwe-chain/mingwe/internal/transaction"
)

type Server struct {
	chain   *chain.Chain
	node    *node.Node
	state   *state.State
	chainID string
}

func New(blockchain *chain.Chain, n *node.Node, chainID string, chainState *state.State) *Server {
	return &Server{
		chain:   blockchain,
		node:    n,
		state:   chainState,
		chainID: chainID,
	}
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/status", s.handleStatus)
	mux.HandleFunc("/mempool", s.handleMempool)
	mux.HandleFunc("/tx", s.handleTransaction)
	mux.HandleFunc("/block", s.handleBlock)
	mux.HandleFunc("/account", s.handleAccount)

	return mux
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	height, err := s.chain.LastHeight()
	if err != nil {
		http.Error(w, "failed to read chain height", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"chain_id":     s.chainID,
		"block_height": height,
		"mempool_size": s.node.MempoolSize(),
		"status":       "running",
	})
}

func (s *Server) handleMempool(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"pending": s.node.MempoolSize(),
		"txs":     s.node.PendingTransactions(100),
	})
}

func (s *Server) handleTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	defer r.Body.Close()

	var tx transaction.Transaction

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&tx); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid transaction JSON",
		})
		return
	}

	var extra interface{}
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "request must contain exactly one JSON object",
		})
		return
	}

	if err := s.node.SubmitTransaction(tx); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]string{
		"message": "transaction accepted into mempool",
	})
}

func (s *Server) handleBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	heightText := r.URL.Query().Get("height")

	var height uint64
	var err error

	if heightText == "" {
		height, err = s.chain.LastHeight()
	} else {
		height, err = strconv.ParseUint(heightText, 10, 64)
	}

	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid block height",
		})
		return
	}

	result, err := s.chain.GetBlock(height)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "block not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleAccount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	address := r.URL.Query().Get("address")
	if address == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "address is required",
		})
		return
	}

	balance, err := s.state.GetBalance(address)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to read account balance",
		})
		return
	}

	nonce, err := s.state.GetNonce(address)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to read account nonce",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"address": address,
		"balance": balance,
		"nonce":   nonce,
	})
}

