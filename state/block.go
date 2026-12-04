package state

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/cockroachdb/pebble"
	"github.com/mingwe-chain/mingwe/transaction"
)

var (
	appliedHeightKey = []byte("meta:applied_height")
	appliedHashKey   = []byte("meta:applied_hash")
	ErrBlockOrder    = errors.New("state block height is not sequential")
	ErrBlockHash     = errors.New("state block hash mismatch")
)

// AppliedBlock reports the last block whose transactions were committed to state.
func (l *Ledger) AppliedBlock() (uint64, string, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.appliedBlockLocked()
}

func (l *Ledger) appliedBlockLocked() (uint64, string, bool, error) {
	heightData, closer, err := l.db.Get(appliedHeightKey)
	if err != nil {
		if errors.Is(err, pebble.ErrNotFound) {
			return 0, "", false, nil
		}
		return 0, "", false, err
	}
	heightDataCopy := append([]byte(nil), heightData...)
	_ = closer.Close()
	if len(heightDataCopy) != 8 {
		return 0, "", false, errors.New("invalid applied block height marker")
	}

	hashData, hashCloser, err := l.db.Get(appliedHashKey)
	if err != nil {
		return 0, "", false, err
	}
	hash := string(hashData)
	_ = hashCloser.Close()
	return binary.BigEndian.Uint64(heightDataCopy), hash, true, nil
}

// InitializeAppliedGenesis records that genesis allocations correspond to the
// persisted genesis block. It is safe to call repeatedly with the same hash.
func (l *Ledger) InitializeAppliedGenesis(genesisHash string) error {
	if len(genesisHash) != 64 {
		return errors.New("invalid genesis block hash")
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	height, hash, exists, err := l.appliedBlockLocked()
	if err != nil {
		return err
	}
	if exists {
		if height != 0 || hash != genesisHash {
			return ErrBlockHash
		}
		return nil
	}

	// Do not mark an uninitialized ledger as having applied genesis.
	_, genesisCloser, genesisErr := l.db.Get([]byte("meta:genesis_config_hash"))
	if errors.Is(genesisErr, pebble.ErrNotFound) {
		return errors.New("genesis allocations must be applied before state initialization")
	}
	if genesisErr != nil {
		return genesisErr
	}
	_ = genesisCloser.Close()

	batch := l.db.NewBatch()
	defer batch.Close()
	if err := batch.Set(appliedHeightKey, encodeAppliedHeight(0), nil); err != nil {
		return err
	}
	if err := batch.Set(appliedHashKey, []byte(genesisHash), nil); err != nil {
		return err
	}
	return l.db.Apply(batch, pebble.Sync)
}

func encodeAppliedHeight(height uint64) []byte {
	data := make([]byte, 8)
	binary.BigEndian.PutUint64(data, height)
	return data
}

// ValidateBlockTransactions performs a deterministic state preflight without
// writing anything. ApplyBlockTransactions repeats the checks under the same
// ledger lock and commits all accounts, fees, and the applied-block marker in
// one Pebble batch.
func (l *Ledger) ValidateBlockTransactions(height uint64, blockHash, chainID string, txs []transaction.Transaction) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _, _, err := l.processBlockLocked(height, blockHash, chainID, txs, false)
	return err
}

func (l *Ledger) ApplyBlockTransactions(height uint64, blockHash, chainID string, txs []transaction.Transaction) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _, batch, err := l.processBlockLocked(height, blockHash, chainID, txs, true)
	if err != nil {
		return err
	}
	if batch == nil {
		return nil // already applied; safe during crash recovery
	}
	defer batch.Close()
	return l.db.Apply(batch, pebble.Sync)
}

func (l *Ledger) processBlockLocked(height uint64, blockHash, chainID string, txs []transaction.Transaction, commit bool) (map[string]Account, uint64, *pebble.Batch, error) {
	if len(blockHash) != 64 || chainID == "" {
		return nil, 0, nil, errors.New("invalid block metadata")
	}
	currentHeight, currentHash, initialized, err := l.appliedBlockLocked()
	if err != nil {
		return nil, 0, nil, err
	}
	if !initialized {
		return nil, 0, nil, errors.New("state genesis marker is not initialized")
	}
	if err := l.auditIfInitializedLocked(); err != nil {
		return nil, 0, nil, err
	}
	if height == currentHeight && blockHash == currentHash {
		return map[string]Account{}, 0, nil, nil // idempotent recovery
	}
	if currentHeight == math.MaxUint64 || height != currentHeight+1 {
		return nil, 0, nil, ErrBlockOrder
	}

	accounts := make(map[string]Account)
	load := func(address string) (Account, error) {
		if account, ok := accounts[address]; ok {
			return account, nil
		}
		account, err := l.GetAccount(address)
		if err != nil {
			return Account{}, err
		}
		accounts[address] = account
		return account, nil
	}

	feePool, err := l.FeePool()
	if err != nil {
		return nil, 0, nil, err
	}
	seen := make(map[string]struct{}, len(txs))
	for i := range txs {
		tx := &txs[i]
		if tx.ChainID != chainID {
			return nil, 0, nil, fmt.Errorf("transaction %d: wrong chain ID", i)
		}
		if err := tx.Verify(); err != nil {
			return nil, 0, nil, fmt.Errorf("transaction %d: %w", i, err)
		}
		hash, err := tx.Hash()
		if err != nil {
			return nil, 0, nil, err
		}
		if _, duplicate := seen[hash]; duplicate {
			return nil, 0, nil, errors.New("duplicate transaction in block")
		}
		seen[hash] = struct{}{}

		if tx.From == tx.To {
			return nil, 0, nil, ErrSameAccount
		}
		if tx.Amount == 0 || tx.Fee == 0 {
			return nil, 0, nil, ErrInvalidAmount
		}
		if tx.Amount > math.MaxUint64-tx.Fee {
			return nil, 0, nil, ErrOverflow
		}
		sender, err := load(tx.From)
		if err != nil {
			return nil, 0, nil, err
		}
		recipient, err := load(tx.To)
		if err != nil {
			return nil, 0, nil, err
		}
		if sender.Nonce != tx.Nonce {
			return nil, 0, nil, ErrInvalidNonce
		}
		cost := tx.Amount + tx.Fee
		if sender.Balance < cost {
			return nil, 0, nil, ErrInsufficient
		}
		if recipient.Balance > math.MaxUint64-tx.Amount || sender.Nonce == math.MaxUint64 || feePool > math.MaxUint64-tx.Fee {
			return nil, 0, nil, ErrOverflow
		}
		sender.Balance -= cost
		sender.Nonce++
		recipient.Balance += tx.Amount
		feePool += tx.Fee
		accounts[tx.From] = sender
		accounts[tx.To] = recipient
	}

	if !commit {
		return accounts, feePool, nil, nil
	}

	batch := l.db.NewBatch()
	for address, account := range accounts {
		data, err := json.Marshal(account)
		if err != nil {
			_ = batch.Close()
			return nil, 0, nil, err
		}
		if err := batch.Set(accountKey(address), data, nil); err != nil {
			_ = batch.Close()
			return nil, 0, nil, err
		}
	}
	feeData, err := json.Marshal(feePool)
	if err != nil {
		_ = batch.Close()
		return nil, 0, nil, err
	}
	if err := batch.Set([]byte(feePoolKey), feeData, nil); err != nil {
		_ = batch.Close()
		return nil, 0, nil, err
	}
	if err := batch.Set(appliedHeightKey, encodeAppliedHeight(height), nil); err != nil {
		_ = batch.Close()
		return nil, 0, nil, err
	}
	if err := batch.Set(appliedHashKey, []byte(blockHash), nil); err != nil {
		_ = batch.Close()
		return nil, 0, nil, err
	}
	return accounts, feePool, batch, nil
}
