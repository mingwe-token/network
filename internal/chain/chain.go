package chain

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/mingwe-chain/mingwe/internal/block"
	"github.com/mingwe-chain/mingwe/internal/state"
	"github.com/mingwe-chain/mingwe/internal/storage"
)

var (
	ErrInvalidChainID  = errors.New("invalid chain ID")
	ErrInvalidHeight   = errors.New("invalid block height")
	ErrInvalidPrevHash = errors.New("invalid previous block hash")
	ErrGenesisExists   = errors.New("genesis already initialized")
	ErrGenesisRequired = errors.New("genesis must be initialized first")
)

type Chain struct {
	store   *block.Store
	state   *state.State
	chainID string
}

func New(db *storage.DB, chainID string) *Chain {
	return &Chain{
		store:   block.NewStore(db),
		state:   state.New(db),
		chainID: chainID,
	}
}

func (c *Chain) InitializeGenesis(genesis block.Block) error {
	if genesis.Header.ChainID != c.chainID {
		return ErrInvalidChainID
	}

	if genesis.Header.Height != 1 {
		return ErrInvalidHeight
	}

	if len(genesis.Header.PreviousHash) != 0 {
		return ErrInvalidPrevHash
	}

	if _, err := c.store.LastHeight(); err == nil {
		return ErrGenesisExists
	}

	return c.store.SaveBlock(genesis)
}

func (c *Chain) AppendBlock(b block.Block) error {
	if b.Header.ChainID != c.chainID {
		return ErrInvalidChainID
	}

	if err := c.ValidateBlockTransactions(b); err != nil {
		return err
	}

	lastHeight, err := c.store.LastHeight()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrGenesisRequired, err)
	}

	if b.Header.Height != lastHeight+1 {
		return ErrInvalidHeight
	}

	lastHash, err := c.store.LastHash()
	if err != nil {
		return err
	}

	if !bytes.Equal(b.Header.PreviousHash, lastHash) {
		return ErrInvalidPrevHash
	}

	transfers := make([]state.TransferRequest, 0, len(b.Transactions))

	for _, tx := range b.Transactions {
		transfers = append(transfers, state.TransferRequest{
			From:          tx.Sender,
			To:            tx.Recipient,
			Amount:        tx.Amount,
			ExpectedNonce: tx.Nonce,
		})
	}

	blockEntries, err := block.StorageEntries(b)
	if err != nil {
		return err
	}

	return c.state.ApplyTransfersWithEntries(transfers, blockEntries)
}

func (c *Chain) GetBlock(height uint64) (*block.Block, error) {
	return c.store.GetBlock(height)
}

func (c *Chain) LastHeight() (uint64, error) {
	return c.store.LastHeight()
}
