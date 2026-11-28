package execution

import (
	"errors"
	"fmt"

	"github.com/mingwe-chain/mingwe/block"
	"github.com/mingwe-chain/mingwe/state"
	"github.com/mingwe-chain/mingwe/transaction"
)

var (
	ErrWrongChain = errors.New("transaction belongs to another chain")
	ErrNilTx      = errors.New("transaction cannot be nil")
)

type Ledger interface {
	ApplyTransaction(from, to string, amount, fee, nonce uint64) error
	ValidateBlockTransactions(height uint64, blockHash, chainID string, txs []transaction.Transaction) error
	ApplyBlockTransactions(height uint64, blockHash, chainID string, txs []transaction.Transaction) error
}

type Executor struct {
	chainID string
	ledger  Ledger
}

func NewExecutor(chainID string, ledger Ledger) (*Executor, error) {
	if chainID == "" {
		return nil, errors.New("chain ID cannot be empty")
	}
	if ledger == nil {
		return nil, errors.New("ledger cannot be nil")
	}
	return &Executor{chainID: chainID, ledger: ledger}, nil
}

// Execute verifies and applies one transaction directly. This is retained for
// unit-level use; block production should use ValidateBlock then ApplyBlock.
func (e *Executor) Execute(tx *transaction.Transaction) (string, error) {
	if tx == nil {
		return "", ErrNilTx
	}
	if tx.ChainID != e.chainID {
		return "", ErrWrongChain
	}
	if err := tx.Verify(); err != nil {
		return "", fmt.Errorf("verify transaction: %w", err)
	}
	hash, err := tx.Hash()
	if err != nil {
		return "", err
	}
	if err := e.ledger.ApplyTransaction(tx.From, tx.To, tx.Amount, tx.Fee, tx.Nonce); err != nil {
		return "", fmt.Errorf("execute transaction: %w", err)
	}
	return hash, nil
}

// ValidateBlock performs signature, chain, block-hash and state preflight checks
// without changing balances. This lets the CLI reject invalid blocks before
// persisting them.
func (e *Executor) ValidateBlock(b *block.Block) error {
	if b == nil {
		return errors.New("block cannot be nil")
	}
	if err := b.Validate(); err != nil {
		return fmt.Errorf("validate block: %w", err)
	}
	for i := range b.Transactions {
		if b.Transactions[i].ChainID != e.chainID {
			return fmt.Errorf("transaction %d: %w", i, ErrWrongChain)
		}
		if err := b.Transactions[i].Verify(); err != nil {
			return fmt.Errorf("transaction %d: %w", i, err)
		}
	}
	return e.ledger.ValidateBlockTransactions(b.Header.Height, b.Hash, e.chainID, b.Transactions)
}

// ApplyBlock atomically commits all transaction state and the state-applied
// marker. If the process stops after the block DB commit, startup can replay it.
func (e *Executor) ApplyBlock(b *block.Block) error {
	if b == nil {
		return errors.New("block cannot be nil")
	}
	if err := b.Validate(); err != nil {
		return fmt.Errorf("validate block: %w", err)
	}
	return e.ledger.ApplyBlockTransactions(b.Header.Height, b.Hash, e.chainID, b.Transactions)
}

var _ Ledger = (*state.Ledger)(nil)
