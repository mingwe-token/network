package chain

import (
	"errors"
	"fmt"
	"sync"

	"github.com/mingwe-chain/mingwe/block"
	"github.com/mingwe-chain/mingwe/blockstore"
	"github.com/mingwe-chain/mingwe/transaction"
)

var (
	ErrGenesisExists = errors.New("genesis block already exists")
	ErrNoGenesis     = errors.New("genesis block is not initialized")
	ErrInvalidNext   = errors.New("block is not the expected next block")
)

type Chain struct {
	store *blockstore.Store
	mu    sync.Mutex
}

func Open(path string) (*Chain, error) {
	store, err := blockstore.Open(path)
	if err != nil {
		return nil, err
	}

	return &Chain{store: store}, nil
}

// InitializeGenesis creates the first block of an empty chain.
func (c *Chain) InitializeGenesis(timestamp int64) (*block.Block, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, exists, err := c.store.LatestHeight()
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrGenesisExists
	}

	genesis := &block.Block{
		Header: block.Header{
			Height:       0,
			PreviousHash: "",
			Timestamp:    timestamp,
		},
	}

	hash, err := genesis.CalculateHash()
	if err != nil {
		return nil, err
	}
	genesis.Hash = hash

	if err := genesis.Validate(); err != nil {
		return nil, err
	}

	if err := c.store.Append(genesis); err != nil {
		return nil, err
	}

	return genesis, nil
}

// LatestBlock returns the current tip of the chain.
func (c *Chain) LatestBlock() (*block.Block, error) {
	height, exists, err := c.store.LatestHeight()
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNoGenesis
	}

	return c.store.GetBlock(height)
}

// NextBlock builds a candidate block on top of the current chain tip.
// It does not store the block.
func (c *Chain) NextBlock(
	txs []transaction.Transaction,
	timestamp int64,
) (*block.Block, error) {
	latest, err := c.LatestBlock()
	if err != nil {
		return nil, err
	}

	if latest.Header.Height == ^uint64(0) {
		return nil, errors.New("block height overflow")
	}

	candidate := &block.Block{
		Header: block.Header{
			Height:       latest.Header.Height + 1,
			PreviousHash: latest.Hash,
			Timestamp:    timestamp,
		},
		Transactions: append([]transaction.Transaction(nil), txs...),
	}

	hash, err := candidate.CalculateHash()
	if err != nil {
		return nil, err
	}
	candidate.Hash = hash

	if err := candidate.Validate(); err != nil {
		return nil, err
	}

	return candidate, nil
}

// CommitBlock validates the candidate against the current tip and stores it.
func (c *Chain) CommitBlock(candidate *block.Block) error {
	if candidate == nil {
		return blockstore.ErrInvalidBlock
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	latestHeight, exists, err := c.store.LatestHeight()
	if err != nil {
		return err
	}
	if !exists {
		return ErrNoGenesis
	}

	latest, err := c.store.GetBlock(latestHeight)
	if err != nil {
		return err
	}

	if latestHeight == ^uint64(0) {
		return errors.New("block height overflow")
	}

	if candidate.Header.Height != latestHeight+1 {
		return ErrInvalidNext
	}

	if candidate.Header.PreviousHash != latest.Hash {
		return ErrInvalidNext
	}

	if err := candidate.Validate(); err != nil {
		return fmt.Errorf("validate candidate block: %w", err)
	}

	return c.store.Append(candidate)
}

// GetBlock retrieves a block by height.
func (c *Chain) GetBlock(height uint64) (*block.Block, error) {
	return c.store.GetBlock(height)
}

func (c *Chain) Close() error {
	return c.store.Close()
}
