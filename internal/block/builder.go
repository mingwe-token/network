package block

import (
	"errors"
	"math"

	"github.com/mingwe-chain/mingwe/internal/transaction"
)

var (
	ErrPreviousBlockRequired = errors.New("previous block is required")
	ErrBlockHeightOverflow   = errors.New("block height overflow")
)

func BuildNext(
	previous *Block,
	transactions []transaction.Transaction,
	timestamp int64,
	appHash []byte,
) (*Block, error) {
	if previous == nil {
		return nil, ErrPreviousBlockRequired
	}

	if previous.Header.Height == math.MaxUint64 {
		return nil, ErrBlockHeightOverflow
	}

	previousHash := previous.Hash()

	next := &Block{
		Header: Header{
			ChainID:      previous.Header.ChainID,
			Height:       previous.Header.Height + 1,
			Timestamp:    timestamp,
			PreviousHash: previousHash[:],
			AppHash:      append([]byte(nil), appHash...),
		},
		Transactions: append(
			[]transaction.Transaction(nil),
			transactions...,
		),
	}

	return next, nil
}
