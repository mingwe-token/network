package chain

import (
	"errors"

	"github.com/cockroachdb/pebble"
	"github.com/mingwe-chain/mingwe/internal/block"
	"github.com/mingwe-chain/mingwe/internal/state"
)

func (c *Chain) InitializeGenesisWithBalances(
	genesis block.Block,
	balances []state.GenesisBalance,
) error {
	if genesis.Header.ChainID != c.chainID {
		return ErrInvalidChainID
	}

	if genesis.Header.Height != 1 {
		return ErrInvalidHeight
	}

	if len(genesis.Header.PreviousHash) != 0 {
		return ErrInvalidPrevHash
	}

	_, err := c.store.LastHeight()
	if err == nil {
		return ErrGenesisExists
	}

	if !errors.Is(err, pebble.ErrNotFound) {
		return err
	}

	balanceEntries, err := state.GenesisEntries(balances)
	if err != nil {
		return err
	}

	blockEntries, err := block.StorageEntries(genesis)
	if err != nil {
		return err
	}

	entries := append(balanceEntries, blockEntries...)

	return c.state.ApplyTransfersWithEntries(nil, entries)
}
