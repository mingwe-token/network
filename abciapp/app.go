package abciapp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/mingwe-chain/mingwe/genesis"
	"github.com/mingwe-chain/mingwe/state"
	"github.com/mingwe-chain/mingwe/transaction"
)

const (
	txOK       uint32 = 0
	txRejected uint32 = 1
)

type App struct {
	abci.BaseApplication

	mu sync.Mutex

	chainID     string
	genesisPath string
	ledger      *state.Ledger

	pendingHeight uint64
	pendingHash   string
	pendingTxs    []transaction.Transaction
	hasPending    bool
}

// New opens a dedicated CometBFT application ledger. It deliberately does not
// open or modify the legacy local-chain databases in data/chain or data/state.
func New(dataDir, genesisPath string) (*App, error) {
	_, _, _, err := genesis.Load(genesisPath, "mingwe-dev-1")
	if err != nil {
		return nil, fmt.Errorf("load MINGWE genesis: %w", err)
	}
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("create application data directory: %w", err)
	}
	ledger, err := state.OpenLedger(filepath.Join(dataDir, "ledger"))
	if err != nil {
		return nil, err
	}
	return &App{
		chainID:     "mingwe-dev-1",
		genesisPath: genesisPath,
		ledger:      ledger,
	}, nil
}

func (app *App) Close() error {
	return app.ledger.Close()
}

func (app *App) InitChain(_ context.Context, req *abci.RequestInitChain) (*abci.ResponseInitChain, error) {
	if req == nil || req.ChainId != app.chainID {
		return nil, fmt.Errorf("CometBFT chain ID must be %q", app.chainID)
	}
	cfg, allocations, configHash, err := genesis.Load(app.genesisPath, app.chainID)
	if err != nil {
		return nil, err
	}
	fixedSupply, err := strconv.ParseUint(cfg.FixedSupply, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("parse genesis fixed supply: %w", err)
	}
	if err := app.ledger.ApplyGenesisAllocationsWithSupply(allocations, fixedSupply, configHash); err != nil {
		return nil, fmt.Errorf("apply MINGWE genesis allocations: %w", err)
	}
	if err := app.ledger.InitializeAppliedGenesis(configHash); err != nil {
		return nil, fmt.Errorf("initialize genesis state marker: %w", err)
	}
	appHash, err := hex.DecodeString(configHash)
	if err != nil {
		return nil, err
	}
	return &abci.ResponseInitChain{AppHash: appHash}, nil
}

func (app *App) Info(_ context.Context, _ *abci.RequestInfo) (*abci.ResponseInfo, error) {
	height, hash, initialized, err := app.ledger.AppliedBlock()
	if err != nil {
		return nil, err
	}
	response := &abci.ResponseInfo{
		Data:            "MINGWE ABCI application",
		Version:         "0.1.0-dev",
		AppVersion:      1,
		LastBlockHeight: int64(height),
	}
	if initialized {
		appHash, err := hex.DecodeString(hash)
		if err != nil {
			return nil, fmt.Errorf("decode persisted app checkpoint: %w", err)
		}
		response.LastBlockAppHash = appHash
	}
	return response, nil
}

// Query exposes read-only committed account state through CometBFT RPC.
// Supported path: /mingwe/account/<40-character-lowercase-address
func (app *App) Query(_ context.Context, req *abci.RequestQuery) (*abci.ResponseQuery, error) {
	if req == nil {
		return &abci.ResponseQuery{Code: txRejected, Log: "empty query"}, nil
	}
	parts := strings.Split(strings.Trim(req.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "mingwe" || parts[1] != "account" {
		return &abci.ResponseQuery{Code: txRejected, Log: "supported query: /mingwe/account/<address>"}, nil
	}
	address := parts[2]
	if len(address) != 40 || strings.ToLower(address) != address {
		return &abci.ResponseQuery{Code: txRejected, Log: "invalid account address"}, nil
	}
	if _, err := hex.DecodeString(address); err != nil {
		return &abci.ResponseQuery{Code: txRejected, Log: "invalid account address"}, nil
	}
	account, err := app.ledger.GetAccount(address)
	if err != nil {
		return nil, err
	}
	height, _, initialized, err := app.ledger.AppliedBlock()
	if err != nil {
		return nil, err
	}
	value, err := json.Marshal(account)
	if err != nil {
		return nil, err
	}
	response := &abci.ResponseQuery{Value: value, Height: int64(height)}
	if !initialized {
		response.Code = txRejected
		response.Log = "genesis is not initialized"
	}
	return response, nil
}

func decodeTx(raw []byte, chainID string) (transaction.Transaction, error) {
	var tx transaction.Transaction
	if err := json.Unmarshal(raw, &tx); err != nil {
		return tx, fmt.Errorf("transaction JSON: %w", err)
	}
	if tx.ChainID != chainID {
		return tx, errors.New("wrong chain ID")
	}
	if err := tx.Verify(); err != nil {
		return tx, err
	}
	return tx, nil
}

func (app *App) CheckTx(_ context.Context, req *abci.RequestCheckTx) (*abci.ResponseCheckTx, error) {
	if req == nil {
		return &abci.ResponseCheckTx{Code: txRejected, Log: "empty CheckTx request"}, nil
	}
	tx, err := decodeTx(req.Tx, app.chainID)
	if err != nil {
		return &abci.ResponseCheckTx{Code: txRejected, Log: err.Error()}, nil
	}
	height, _, initialized, err := app.ledger.AppliedBlock()
	if err != nil {
		return nil, err
	}
	if !initialized {
		return &abci.ResponseCheckTx{Code: txRejected, Log: "genesis is not initialized"}, nil
	}
	if height == ^uint64(0) {
		return &abci.ResponseCheckTx{Code: txRejected, Log: "height overflow"}, nil
	}
	// CheckTx is a mempool precheck only. FinalizeBlock revalidates against
	// the exact committed state and block ordering.
	err = app.ledger.ValidateBlockTransactions(height+1, strings.Repeat("0", 64), app.chainID, []transaction.Transaction{tx})
	if err != nil {
		return &abci.ResponseCheckTx{Code: txRejected, Log: err.Error()}, nil
	}
	return &abci.ResponseCheckTx{Code: txOK, GasWanted: int64(tx.GasLimit)}, nil
}

func isExpectedTxFailure(err error) bool {
	return errors.Is(err, state.ErrInvalidAmount) ||
		errors.Is(err, state.ErrInsufficient) ||
		errors.Is(err, state.ErrInvalidNonce) ||
		errors.Is(err, state.ErrSameAccount) ||
		errors.Is(err, state.ErrOverflow) ||
		errors.Is(err, state.ErrEmptyAddress)
}

func (app *App) FinalizeBlock(_ context.Context, req *abci.RequestFinalizeBlock) (*abci.ResponseFinalizeBlock, error) {
	if req == nil || req.Height <= 0 || len(req.Hash) != sha256.Size {
		return nil, errors.New("invalid FinalizeBlock height or block hash")
	}
	app.mu.Lock()
	defer app.mu.Unlock()

	blockHash := hex.EncodeToString(req.Hash)
	committedHeight, _, initialized, err := app.ledger.AppliedBlock()
	if err != nil {
		return nil, err
	}
	if !initialized || uint64(req.Height) != committedHeight+1 {
		// CometBFT may replay a block already committed before a process
		// interruption. The exact same height/hash is accepted for idempotent
		// recovery; all other ordering errors are fatal.
		if initialized && uint64(req.Height) == committedHeight {
			_, committedHash, _, markerErr := app.ledger.AppliedBlock()
			if markerErr == nil && committedHash == blockHash {
				app.pendingHeight = uint64(req.Height)
				app.pendingHash = blockHash
				app.pendingTxs = nil
				app.hasPending = true
				return &abci.ResponseFinalizeBlock{
					TxResults: makeResults(len(req.Txs), txOK),
					AppHash:   append([]byte(nil), req.Hash...),
				}, nil
			}
		}
		return nil, fmt.Errorf("FinalizeBlock height %d does not follow committed height %d", req.Height, committedHeight)
	}

	accepted := make([]transaction.Transaction, 0, len(req.Txs))
	results := make([]*abci.ExecTxResult, 0, len(req.Txs))
	seen := make(map[string]struct{}, len(req.Txs))
	for i, raw := range req.Txs {
		tx, decodeErr := decodeTx(raw, app.chainID)
		if decodeErr != nil {
			results = append(results, failedResult(decodeErr))
			continue
		}
		txHash, hashErr := tx.Hash()
		if hashErr != nil {
			results = append(results, failedResult(hashErr))
			continue
		}
		if _, duplicate := seen[txHash]; duplicate {
			results = append(results, failedResult(errors.New("duplicate transaction in block")))
			continue
		}
		candidate := append(append([]transaction.Transaction(nil), accepted...), tx)
		validateErr := app.ledger.ValidateBlockTransactions(uint64(req.Height), blockHash, app.chainID, candidate)
		if validateErr != nil {
			if isExpectedTxFailure(validateErr) {
				results = append(results, failedResult(validateErr))
				continue
			}
			return nil, fmt.Errorf("preflight transaction %d: %w", i, validateErr)
		}
		accepted = append(accepted, tx)
		seen[txHash] = struct{}{}
		results = append(results, &abci.ExecTxResult{Code: txOK, GasWanted: int64(tx.GasLimit), GasUsed: int64(tx.GasLimit)})
	}

	// This app hash is a deterministic block-checkpoint hash for the current
	// prototype. It is not yet a Merkle root over account storage; state proofs
	// and a dedicated state commitment are a later protocol task.
	app.pendingHeight = uint64(req.Height)
	app.pendingHash = blockHash
	app.pendingTxs = accepted
	app.hasPending = true
	return &abci.ResponseFinalizeBlock{
		TxResults: results,
		AppHash:   append([]byte(nil), req.Hash...),
	}, nil
}

func makeResults(n int, code uint32) []*abci.ExecTxResult {
	results := make([]*abci.ExecTxResult, n)
	for i := range results {
		results[i] = &abci.ExecTxResult{Code: code}
	}
	return results
}

func failedResult(err error) *abci.ExecTxResult {
	return &abci.ExecTxResult{Code: txRejected, Log: err.Error()}
}

func (app *App) Commit(_ context.Context, _ *abci.RequestCommit) (*abci.ResponseCommit, error) {
	app.mu.Lock()
	defer app.mu.Unlock()
	if !app.hasPending {
		return nil, errors.New("Commit called without a successful FinalizeBlock")
	}
	err := app.ledger.ApplyBlockTransactions(
		app.pendingHeight,
		app.pendingHash,
		app.chainID,
		app.pendingTxs,
	)
	if err != nil {
		return nil, fmt.Errorf("persist finalized MINGWE state: %w", err)
	}
	app.pendingTxs = nil
	app.pendingHash = ""
	app.pendingHeight = 0
	app.hasPending = false
	return &abci.ResponseCommit{}, nil
}

// Ensure that the standard CometBFT ABCI application interface is satisfied.
var _ abci.Application = (*App)(nil)
