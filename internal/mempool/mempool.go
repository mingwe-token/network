package mempool

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"

	"github.com/mingwe-chain/mingwe/internal/transaction"
)

var (
	ErrInvalidTransaction = errors.New("invalid transaction")
	ErrDuplicate          = errors.New("transaction already exists")
	ErrPoolFull           = errors.New("mempool is full")
)

type Pool struct {
	mu      sync.Mutex
	chainID string
	maxSize int
	txs     []transaction.Transaction
	known   map[string]struct{}
}

func New(chainID string, maxSize int) *Pool {
	if maxSize <= 0 {
		maxSize = 10000
	}

	return &Pool{
		chainID: chainID,
		maxSize: maxSize,
		txs:     make([]transaction.Transaction, 0),
		known:   make(map[string]struct{}),
	}
}

func transactionID(tx transaction.Transaction) string {
	hash := sha256.Sum256(append(tx.SigningBytes(), tx.Signature...))
	return hex.EncodeToString(hash[:])
}

func (p *Pool) Add(tx transaction.Transaction) error {
	if err := tx.ValidateBasic(p.chainID); err != nil {
		return err
	}

	if !tx.VerifySender() {
		return ErrInvalidTransaction
	}

	id := transactionID(tx)

	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.known[id]; exists {
		return ErrDuplicate
	}

	if len(p.txs) >= p.maxSize {
		return ErrPoolFull
	}

	p.txs = append(p.txs, tx)
	p.known[id] = struct{}{}

	return nil
}

func (p *Pool) Pending(limit int) []transaction.Transaction {
	p.mu.Lock()
	defer p.mu.Unlock()

	if limit <= 0 || limit > len(p.txs) {
		limit = len(p.txs)
	}

	result := make([]transaction.Transaction, limit)
	copy(result, p.txs[:limit])

	return result
}

func (p *Pool) RemoveIncluded(included []transaction.Transaction) {
	p.mu.Lock()
	defer p.mu.Unlock()

	remove := make(map[string]struct{}, len(included))
	for _, tx := range included {
		remove[transactionID(tx)] = struct{}{}
	}

	remaining := p.txs[:0]

	for _, tx := range p.txs {
		id := transactionID(tx)

		if _, found := remove[id]; found {
			delete(p.known, id)
			continue
		}

		remaining = append(remaining, tx)
	}

	p.txs = remaining
}

func (p *Pool) Size() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return len(p.txs)
}
