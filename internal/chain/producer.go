package chain

import (
	"github.com/mingwe-chain/mingwe/internal/block"
	"github.com/mingwe-chain/mingwe/internal/transaction"
)

func (c *Chain) ProduceBlock(
	txs []transaction.Transaction,
	timestamp int64,
) (*block.Block, error) {
	lastHeight, err := c.store.LastHeight()
	if err != nil {
		return nil, err
	}

	previous, err := c.store.GetBlock(lastHeight)
	if err != nil {
		return nil, err
	}

	next, err := block.BuildNext(
		previous,
		txs,
		timestamp,
		nil,
	)
	if err != nil {
		return nil, err
	}

	if err := c.AppendBlock(*next); err != nil {
		return nil, err
	}

	return next, nil
}
