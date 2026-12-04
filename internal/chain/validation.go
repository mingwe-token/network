package chain

import (
	"errors"

	"github.com/mingwe-chain/mingwe/internal/block"
)

var ErrInvalidBlockTransaction = errors.New("invalid block transaction")

func (c *Chain) ValidateBlockTransactions(b block.Block) error {
	if b.Header.ChainID != c.chainID {
		return ErrInvalidChainID
	}

	for _, tx := range b.Transactions {
		if err := tx.ValidateBasic(c.chainID); err != nil {
			return ErrInvalidBlockTransaction
		}

		if !tx.VerifySender() {
			return ErrInvalidBlockTransaction
		}
	}

	return nil
}
